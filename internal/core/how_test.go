package core_test

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/abduelhamit/how-huh/internal/core"
)

//go:embed prompts/how.md
var howPrompt string

// runHow runs How the way main does, on a non-TTY stdin holding stdin.
func runHow(t *testing.T, b *fakeBackend, tools []string, stdin string, args ...string) result {
	t.Helper()
	var out, errb bytes.Buffer
	code := core.How(context.Background(), b, core.Process{
		Stdin:  strings.NewReader(stdin),
		Stdout: &out,
		Stderr: &errb,
		Env:    zshEnglish,
		OS:     "macOS 15.5",
		Tools:  tools,
	}, args)
	return result{code, out.String(), errb.String(), b.calls}
}

func TestHowPrintsTheBareCommand(t *testing.T) {
	b := &fakeBackend{answer: `{"command":"fd --size +100m"}`}
	r := runHow(t, b, []string{"fd", "brew"}, "ignored stdin", "find", "files", "over", "100", "MB")

	if r.code != 0 {
		t.Fatalf("exit %d, stderr %q", r.code, r.stderr)
	}
	if r.stdout != "fd --size +100m\n" {
		t.Errorf("stdout = %q, want the bare command", r.stdout)
	}
	if r.stderr != "" {
		t.Errorf("stderr = %q, want nothing", r.stderr)
	}
	if len(r.calls) != 1 {
		t.Fatalf("%d Backend calls, want 1", len(r.calls))
	}
	c := r.calls[0]
	want := "<context>\nos: macOS 15.5\nshell: zsh\nanswer language: en\ninstalled tools: fd, brew\n</context>\n<task>\nfind files over 100 MB\n</task>"
	if c.user != want {
		t.Errorf("user message:\n%s\nwant:\n%s", c.user, want)
	}
	probeList := "rg, fd, bat, eza, fzf, tree, jq, yq, sd, watch, pv, parallel, gsed, gawk, gdate, gfind, ggrep, gxargs, gtimeout, curl, wget, rsync, brew, apt, dnf, pacman, zypper, apk, nix, flatpak, snap, git, gh, docker, podman, kubectl, python3, node, ffmpeg, magick, convert, exiftool, 7z, zstd, xclip, xsel, wl-copy"
	if want := strings.Replace(howPrompt, "{{PROBE_LIST}}", probeList, 1); c.system != want {
		t.Errorf("system prompt:\n%s\nwant how.md with the probe list filled in", c.system)
	}
	var schema, wantSchema any
	got, _ := json.Marshal(c.schema)
	json.Unmarshal(got, &schema)
	json.Unmarshal([]byte(`{"type":"object","properties":{"command":{"type":"string"}},"required":["command"],"additionalProperties":false}`), &wantSchema)
	if !reflect.DeepEqual(schema, wantSchema) {
		t.Errorf("schema = %s", got)
	}
}

func TestNoInstalledToolsIsSaidOutright(t *testing.T) {
	r := runHow(t, &fakeBackend{answer: `{"command":"ls"}`}, nil, "", "list files")
	if want := "\ninstalled tools: none\n</context>\n"; !strings.Contains(r.calls[0].user, want) {
		t.Errorf("user message:\n%s\nwant %q", r.calls[0].user, want)
	}
}

func TestInstalledToolsAreTheProbedToolsOnPATH(t *testing.T) {
	dir := t.TempDir()
	for name, mode := range map[string]os.FileMode{"jq": 0o755, "rg": 0o755, "fd": 0o644, "unprobed": 0o755} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, mode); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)

	// In probe-list order; fd isn't executable, unprobed isn't on the list.
	if got, want := core.InstalledTools(), []string{"rg", "jq"}; !reflect.DeepEqual(got, want) {
		t.Errorf("InstalledTools() = %v, want %v", got, want)
	}
}

func TestNoCommandSaysSoAndExits1(t *testing.T) {
	const (
		line1 = "how: Claude gave no command for that.\n"
		line3 = "Try rephrasing the task.\n"
	)
	tests := []struct {
		name   string
		b      *fakeBackend
		stderr string
	}{
		{"empty command", &fakeBackend{answer: `{"command":""}`}, line1 + line3},
		{"blank command", &fakeBackend{answer: `{"command":"  \n"}`}, line1 + line3},
		{"refusal with explanation", &fakeBackend{err: &core.Refusal{Text: "I can't help with that."}}, line1 + "  I can't help with that.\n" + line3},
		{"refusal without explanation", &fakeBackend{err: &core.Refusal{}}, line1 + line3},
		{"text instead of JSON", &fakeBackend{answer: "That's not a shell task.\n"}, line1 + "  That's not a shell task.\n" + line3},
		{"cut off at max_tokens", &fakeBackend{answer: `{"command":"find . -na`, err: core.ErrCutOff}, line1 + line3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := runHow(t, tt.b, nil, "", "tell me a joke")
			if r.code != 1 {
				t.Errorf("exit %d, want 1", r.code)
			}
			if r.stderr != tt.stderr {
				t.Errorf("stderr:\n%s\nwant:\n%s", r.stderr, tt.stderr)
			}
			if r.stdout != "" {
				t.Errorf("stdout = %q, want nothing", r.stdout)
			}
		})
	}
}

func TestBareHowOnATTYAsksForTheTask(t *testing.T) {
	r := runAtPrompt(t, core.How, &fakeBackend{answer: `{"command":"date -u"}`}, "utc time", "\r")
	if r.code != 0 {
		t.Fatalf("exit %d, stderr %q", r.code, r.stderr)
	}
	if !strings.Contains(r.stderr, "What do you want to do?") {
		t.Errorf("stderr lacks the prompt: %q", r.stderr)
	}
	if !strings.HasSuffix(r.calls[0].user, "<task>\nutc time\n</task>") {
		t.Errorf("user message:\n%s", r.calls[0].user)
	}
	if r.stdout != "date -u\n" {
		t.Errorf("stdout = %q", r.stdout)
	}
}

func TestHowHelpShowsDoubleQuotedExamplesAndBareUse(t *testing.T) {
	r := runHow(t, &fakeBackend{}, nil, "", "--help")
	if r.code != 0 {
		t.Errorf("exit %d, want 0", r.code)
	}
	for _, want := range []string{`how "find files over 100 MB"`, "Run how bare"} {
		if !strings.Contains(r.stdout, want) {
			t.Errorf("help lacks %q:\n%s", want, r.stdout)
		}
	}
	if len(r.calls) != 0 {
		t.Errorf("%d Backend calls, want 0", len(r.calls))
	}
}

func TestHowEmptyInputPrintsUsageAndExits2(t *testing.T) {
	r := runHow(t, &fakeBackend{}, nil, " \n")
	if r.code != 2 || !strings.Contains(r.stderr, "Usage: how") || len(r.calls) != 0 {
		t.Errorf("exit %d, stderr %q, %d calls", r.code, r.stderr, len(r.calls))
	}
}

func TestShellInitPrintsTheWrapperForZshBashAndFish(t *testing.T) {
	for shell, want := range map[string]string{
		"zsh":  `print -z -- "$cmd"`,
		"bash": `read -e -r -i "$cmd" -p "${PS1@P}"`,
		"fish": `commandline -r --`,
	} {
		r := runHow(t, &fakeBackend{}, nil, "", "--shell-init", shell)
		if r.code != 0 || !strings.Contains(r.stdout, want) || r.stderr != "" || len(r.calls) != 0 {
			t.Errorf("--shell-init %s: exit %d, stderr %q, %d calls, stdout:\n%s\nwant 0 and code with %q", shell, r.code, r.stderr, len(r.calls), r.stdout, want)
		}
	}
}

func TestShellInitWithAnyOtherShellIsAUsageError(t *testing.T) {
	for _, args := range [][]string{{"--shell-init"}, {"--shell-init", "sh"}, {"--shell-init", "zsh", "bash"}} {
		r := runHow(t, &fakeBackend{}, nil, "", args...)
		if r.code != 2 || r.stdout != "" || !strings.Contains(r.stderr, "Usage: how") || len(r.calls) != 0 {
			t.Errorf("%q: exit %d, stdout %q, stderr %q, %d calls; want 2 and usage on stderr", args, r.code, r.stdout, r.stderr, len(r.calls))
		}
	}
}
