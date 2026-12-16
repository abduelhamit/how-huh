package core_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/abduelhamit/how-huh/internal/core"
)

const (
	zshLine  = `command -v how >/dev/null && eval "$(how --shell-init zsh)"  # how-huh shell wrapper`
	bashLine = `command -v how >/dev/null && eval "$(how --shell-init bash)"  # how-huh shell wrapper`
	fishLine = `command -q how; and how --shell-init fish | source`
	offer    = "[Y/n]"
)

// home is a temp home with a stub pbcopy first on PATH, so Copy succeeds
// anywhere: the offer follows a successful answer. The stub writes what it's
// given to the home's clipboard file.
func home(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	if err := os.Mkdir(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	stub := "#!/bin/sh\n/bin/cat > '" + filepath.Join(dir, "clipboard") + "'\n"
	if err := os.WriteFile(filepath.Join(bin, "pbcopy"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return dir
}

// fakeBash is a bash that passes or fails the wrapper's version check,
// whatever it's asked to run.
func fakeBash(t *testing.T, ok bool) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "bash")
	code := map[bool]string{true: "0", false: "1"}[ok]
	if err := os.WriteFile(path, []byte("#!/bin/sh\nexit "+code+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// parentIs is a Process.Parent that names parent.
func parentIs(parent string) func() string { return func() string { return parent } }

// copyAs runs How as parent's child in env, picks Copy, then types keys.
func copyAs(t *testing.T, parent string, env []string, keys ...string) result {
	t.Helper()
	p := core.Process{StdinTTY: true, StdoutTTY: true, Env: env, Parent: parentIs(parent)}
	return run(t, core.How, &fakeBackend{answer: `{"command":"ls -lS"}`}, p, []string{"list files by size"}, append([]string{pickCopy}, keys...)...)
}

func offered(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, "how-huh", "wrapper-offered"))
	return err == nil
}

func TestYesToTheWrapperOfferWritesTheLineForTheTargetShell(t *testing.T) {
	for name, tt := range map[string]struct {
		parent string
		env    func(home string) []string
		file   string // under home
		line   string
	}{
		"zsh login shell": {"-zsh", func(h string) []string { return []string{"HOME=" + h, "SHELL=/bin/sh"} }, ".zshrc", zshLine},
		"zsh in ZDOTDIR": {"/bin/zsh", func(h string) []string {
			return []string{"HOME=" + h, "ZDOTDIR=" + h + "/zdot", "SHELL=/usr/bin/fish"}
		}, "zdot/.zshrc", zshLine},
		"bash from $SHELL": {"node", func(h string) []string { return []string{"HOME=" + h, "SHELL=" + fakeBash(t, true)} }, ".bashrc", bashLine},
		"fish":             {"/opt/homebrew/bin/fish", func(h string) []string { return []string{"HOME=" + h, "SHELL=/bin/zsh"} }, ".config/fish/conf.d/how-huh.fish", fishLine},
		"fish in XDG_CONFIG_HOME": {"fish", func(h string) []string {
			return []string{"HOME=" + h, "XDG_CONFIG_HOME=" + h + "/cfg"}
		}, "cfg/fish/conf.d/how-huh.fish", fishLine},
	} {
		t.Run(name, func(t *testing.T) {
			h := home(t)
			r := copyAs(t, tt.parent, tt.env(h), "\r")
			if r.code != 0 || !strings.Contains(r.stderr, offer) {
				t.Fatalf("exit %d, stderr:\n%s\nwant 0 and the offer", r.code, ansi.Strip(r.stderr))
			}
			file := filepath.Join(h, tt.file)
			got, err := os.ReadFile(file)
			if err != nil || !strings.HasSuffix(string(got), tt.line+"\n") {
				t.Errorf("%s = %q, %v; want it to end with the line", tt.file, got, err)
			}
			stderr := ansi.Strip(r.stderr)
			for _, want := range []string{file, tt.line, "Open a new shell (or source the file)", "To remove it, delete that line."} {
				if !strings.Contains(stderr, want) {
					t.Errorf("stderr lacks %q:\n%s", want, stderr)
				}
			}
			if !offered(filepath.Join(h, ".local", "state")) {
				t.Errorf("no marker under ~/.local/state/how-huh")
			}
		})
	}
}

func TestTheWrapperOfferIsSkippedAndComesBackOnALaterRun(t *testing.T) {
	ok := &fakeBackend{answer: `{"command":"ls -lS"}`}
	for name, tt := range map[string]struct {
		b         *fakeBackend
		parent    string
		env       []string
		stdoutTTY bool
		keys      []string
	}{
		"after an error":     {&fakeBackend{err: &core.Error{What: "couldn't get an answer from Claude Code."}}, "zsh", nil, true, nil},
		"after Cancel":       {ok, "zsh", nil, true, []string{pickCancel}},
		"after Ctrl-C":       {ok, "zsh", nil, true, []string{"\x03"}},
		"without a TTY":      {ok, "zsh", nil, false, nil},
		"in sh":              {ok, "sh", []string{"SHELL=/usr/bin/nu"}, true, []string{pickCopy}},
		"in bash before 4.4": {ok, fakeBash(t, false), nil, true, []string{pickCopy}},
		"under the wrapper":  {ok, "zsh", []string{"HOWHUH_WRAPPER=zsh"}, false, []string{pickRun}},
	} {
		t.Run(name, func(t *testing.T) {
			h := home(t)
			env := append([]string{"HOME=" + h}, tt.env...)
			p := core.Process{StdinTTY: true, StdoutTTY: tt.stdoutTTY, Env: env, Parent: parentIs(tt.parent)}
			// "n" answers an offer made by mistake, so the test fails rather than hangs.
			r := run(t, core.How, tt.b, p, []string{"list files by size"}, append(tt.keys, "n\r")...)
			if strings.Contains(r.stderr, offer) || offered(filepath.Join(h, ".local", "state")) {
				t.Fatalf("offered, or the marker was written; stderr:\n%s", ansi.Strip(r.stderr))
			}
			if r := copyAs(t, "zsh", []string{"HOME=" + h}, "n\r"); !strings.Contains(r.stderr, offer) {
				t.Errorf("a later run doesn't offer; stderr:\n%s", ansi.Strip(r.stderr))
			}
		})
	}
}

func TestWithoutAHomeTheWrapperOfferWritesNothing(t *testing.T) {
	home(t) // for pbcopy
	cwd := t.TempDir()
	t.Chdir(cwd)
	r := copyAs(t, "zsh", []string{"XDG_STATE_HOME=state", "XDG_CONFIG_HOME=cfg"}, "\r")
	entries, _ := os.ReadDir(cwd)
	if strings.Contains(r.stderr, offer) || len(entries) > 0 {
		t.Errorf("offered, or wrote %v into the cwd; stderr:\n%s", entries, ansi.Strip(r.stderr))
	}
}

func TestTheWrapperOfferIsShownOnceWhateverTheAnswer(t *testing.T) {
	for name, answer := range map[string]string{"no": "n\r", "Esc": "\x1b", "yes": "\r"} {
		t.Run(name, func(t *testing.T) {
			h := home(t)
			env := []string{"HOME=" + h, "XDG_STATE_HOME=" + h + "/state"}
			if r := copyAs(t, "zsh", env, answer); !strings.Contains(r.stderr, offer) || !offered(h+"/state") {
				t.Fatalf("no offer, or no marker under XDG_STATE_HOME; stderr:\n%s", ansi.Strip(r.stderr))
			}
			// "n" answers an offer made again, so the test fails rather than hangs.
			if r := copyAs(t, "zsh", env, "n\r"); r.code != 0 || strings.Contains(r.stderr, offer) {
				t.Errorf("exit %d, offered again; stderr:\n%s", r.code, ansi.Strip(r.stderr))
			}
		})
	}
}

func TestNoToTheWrapperOfferSaysWhereToPutTheLine(t *testing.T) {
	h := home(t)
	r := copyAs(t, "zsh", []string{"HOME=" + h}, "n\r")
	want := "Skipped. To add it later, put `" + zshLine + "` in `" + filepath.Join(h, ".zshrc") + "`.\n"
	if r.code != 0 || !strings.HasSuffix(ansi.Strip(r.stderr), want) {
		t.Errorf("exit %d, stderr:\n%s\nwant 0 and to end with:\n%s", r.code, ansi.Strip(r.stderr), want)
	}
	if _, err := os.Stat(filepath.Join(h, ".zshrc")); err == nil {
		t.Errorf(".zshrc was written")
	}
}

func TestYesToTheWrapperOfferAppendsToTheRcFile(t *testing.T) {
	h := home(t)
	rc := filepath.Join(h, ".zshrc")
	if err := os.WriteFile(rc, []byte("export EDITOR=vi"), 0o644); err != nil { // no final newline
		t.Fatal(err)
	}
	copyAs(t, "zsh", []string{"HOME=" + h}, "y\r")
	if got, _ := os.ReadFile(rc); string(got) != "export EDITOR=vi\n"+zshLine+"\n" {
		t.Errorf(".zshrc = %q, want the old content, then the line on its own", got)
	}
}

func TestAFailedWriteSaysWhyAndWhereToPutTheLine(t *testing.T) {
	h := home(t)
	notADir := filepath.Join(h, "file")
	if err := os.WriteFile(notADir, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	r := copyAs(t, "zsh", []string{"HOME=" + h, "ZDOTDIR=" + notADir}, "\r")
	stderr := ansi.Strip(r.stderr)
	want := "Skipped. To add it later, put `" + zshLine + "` in `" + filepath.Join(notADir, ".zshrc") + "`.\n"
	if r.code != 0 || !strings.Contains(stderr, "how: couldn't set up the shell wrapper.\n  ") || !strings.Contains(stderr, "not a directory") || !strings.HasSuffix(stderr, want) {
		t.Errorf("exit %d, stderr:\n%s\nwant 0, the error and:\n%s", r.code, stderr, want)
	}
}

func TestAFailedMarkerWriteIsIgnored(t *testing.T) {
	h := home(t)
	notADir := filepath.Join(h, "file")
	if err := os.WriteFile(notADir, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	r := copyAs(t, "zsh", []string{"HOME=" + h, "XDG_STATE_HOME=" + notADir}, "\r")
	if got, _ := os.ReadFile(filepath.Join(h, ".zshrc")); r.code != 0 || strings.Contains(r.stderr, "how:") || !strings.Contains(string(got), zshLine) {
		t.Errorf("exit %d, .zshrc %q, stderr:\n%s\nwant 0, the line and no error", r.code, got, ansi.Strip(r.stderr))
	}
}

func TestInALoginBashTheWrapperOfferChecksTheBashInSHELL(t *testing.T) {
	for name, tt := range map[string]struct {
		pathBashOK bool // whether the bash on PATH passes the version check
		shell      func(t *testing.T) string
		want       bool
	}{
		"$SHELL is bash":    {false, func(t *testing.T) string { return fakeBash(t, true) }, true},
		"$SHELL is no bash": {true, func(t *testing.T) string { return "/bin/zsh" }, false},
	} {
		t.Run(name, func(t *testing.T) {
			h := home(t)
			t.Setenv("PATH", filepath.Dir(fakeBash(t, tt.pathBashOK))+string(os.PathListSeparator)+os.Getenv("PATH"))
			// "n" answers an offer made by mistake, so the test fails rather than hangs.
			r := copyAs(t, "-bash", []string{"HOME=" + h, "SHELL=" + tt.shell(t)}, "n\r")
			if got := strings.Contains(r.stderr, offer); got != tt.want {
				t.Errorf("offered = %v, want %v; stderr:\n%s", got, tt.want, ansi.Strip(r.stderr))
			}
		})
	}
}

func TestTheWrapperOfferFollowsRunItWhateverTheCommandsExitCode(t *testing.T) {
	h := home(t)
	p := core.Process{StdinTTY: true, StdoutTTY: true, Env: []string{"HOME=" + h, "SHELL=/bin/sh"}, Parent: parentIs("zsh")}
	// The answer succeeded, though the command failed.
	r := run(t, core.How, &fakeBackend{answer: `{"command":"exit 3"}`}, p, []string{"fail"}, pickRun, "n\r")
	if r.code != 3 || !strings.Contains(r.stderr, offer) {
		t.Errorf("exit %d, stderr:\n%s\nwant 3 and the offer", r.code, ansi.Strip(r.stderr))
	}
}
