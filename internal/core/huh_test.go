package core_test

import (
	"bytes"
	"cmp"
	"context"
	_ "embed"
	"errors"
	"io"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/abduelhamit/how-huh/internal/core"
)

//go:embed prompts/huh.md
var huhPrompt string

type call struct {
	system, user string
	schema       map[string]any
}

// fakeBackend records each Ask and replies with a scripted answer or error:
// the next of replies, if any are left, else answer and err.
type fakeBackend struct {
	calls   []call
	answer  string
	err     error
	replies []reply
}

type reply struct {
	answer string
	err    error
}

func (f *fakeBackend) Ask(_ context.Context, system, user string, schema map[string]any) (string, error) {
	f.calls = append(f.calls, call{system, user, schema})
	if n := len(f.calls); n <= len(f.replies) {
		return f.replies[n-1].answer, f.replies[n-1].err
	}
	return f.answer, f.err
}

type result struct {
	code           int
	stdout, stderr string
	calls          []call
}

// run runs How or Huh as p with args, capturing its output and a
// fakeBackend's calls. On a TTY stdin, unless p brings its own, it types
// each of keys into a form of its own: the nth once the nth form has drawn,
// as a form that finds its keys typed ahead ends without drawing.
func run(t *testing.T, cmd func(context.Context, core.Backend, core.Process, []string) int, b core.Backend, p core.Process, args []string, keys ...string) result {
	t.Helper()
	var out bytes.Buffer
	errb := &lockedBuffer{}
	done := make(chan struct{})
	defer close(done)
	if p.StdinTTY && p.Stdin == nil {
		// A file, not an io.Pipe: bubbletea can only stop reading a file when a
		// form ends, so an io.Pipe's reader would eat the next form's keys.
		pr, pw, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { pr.Close(); pw.Close() })
		go func() {
			const start = "\x1b[?2004h" // bracketed paste on: bubbletea starts a form
			for i, k := range keys {
				for {
					s := errb.String()
					if strings.Count(s, start) > i && strings.TrimSpace(ansi.Strip(s[strings.LastIndex(s, start):])) != "" {
						break
					}
					select {
					case <-done: // no form for this key
						return
					case <-time.After(10 * time.Millisecond):
					}
				}
				pw.WriteString(k)
			}
		}()
		p.Stdin = pr
	}
	p.Stdout, p.Stderr, p.OS = &out, errb, cmp.Or(p.OS, "macOS 15.5")
	code := cmd(context.Background(), b, p, args)
	r := result{code: code, stdout: out.String(), stderr: errb.String()}
	if f, ok := b.(*fakeBackend); ok {
		r.calls = f.calls
	}
	return r
}

// lockedBuffer is a bytes.Buffer that run's typist reads while a form writes it.
type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

// runHuh runs Huh the way main does, on a non-TTY stdin holding stdin.
func runHuh(t *testing.T, b *fakeBackend, env []string, stdin string, args ...string) result {
	t.Helper()
	return run(t, core.Huh, b, core.Process{Stdin: strings.NewReader(stdin), Env: env}, args)
}

// onATTY is a bare run on a terminal, which asks for the text at a prompt.
var onATTY = core.Process{StdinTTY: true, Env: zshEnglish}

// Text colors of glamour's dark and light styles.
const darkText, lightText = "38;5;252", "38;5;234"

var zshEnglish = []string{"SHELL=/bin/zsh", "LANG=en_US.UTF-8", "TERM=xterm-256color"}

func TestArgumentsAreJoinedIntoTheCommand(t *testing.T) {
	b := &fakeBackend{answer: "Lists files."}
	r := runHuh(t, b, zshEnglish, "ignored stdin", "ls", "-la", "/tmp")

	if r.code != 0 {
		t.Fatalf("exit %d, stderr %q", r.code, r.stderr)
	}
	if r.stdout != "Lists files.\n" {
		t.Errorf("stdout = %q", r.stdout)
	}
	if len(r.calls) != 1 {
		t.Fatalf("%d Backend calls, want 1", len(r.calls))
	}
	c := r.calls[0]
	want := "<context>\nos: macOS 15.5\nshell: zsh\nanswer language: en\n</context>\n<command>\nls -la /tmp\n</command>"
	if c.user != want {
		t.Errorf("user message:\n%s\nwant:\n%s", c.user, want)
	}
	if c.system != huhPrompt {
		t.Errorf("system prompt is not huh.md unchanged")
	}
	if c.schema != nil {
		t.Errorf("schema = %v, want nil", c.schema)
	}
}

func TestContextFollowsTheEnv(t *testing.T) {
	tests := []struct {
		name      string
		env       []string
		wantShell string
		wantLang  string
	}{
		{"LANG", []string{"SHELL=/bin/zsh", "LANG=de_DE.UTF-8"}, "zsh", "de"},
		{"LC_ALL wins", []string{"SHELL=/bin/zsh", "LC_ALL=fr_FR.UTF-8", "LC_MESSAGES=es_ES", "LANG=de_DE"}, "zsh", "fr"},
		{"empty LC_ALL is skipped", []string{"SHELL=/bin/zsh", "LC_ALL=", "LC_MESSAGES=es_ES", "LANG=de_DE"}, "zsh", "es"},
		{"no region", []string{"SHELL=/bin/zsh", "LANG=ja"}, "zsh", "ja"},
		{"unset", []string{"SHELL=/bin/zsh"}, "zsh", "en"},
		{"C", []string{"SHELL=/bin/zsh", "LANG=C"}, "zsh", "en"},
		{"C.UTF-8", []string{"SHELL=/bin/zsh", "LC_ALL=C.UTF-8", "LANG=de_DE.UTF-8"}, "zsh", "en"},
		{"POSIX", []string{"SHELL=/bin/zsh", "LANG=POSIX"}, "zsh", "en"},
		{"unknown shell as is", []string{"SHELL=/opt/homebrew/bin/nu", "LANG=en_GB.UTF-8"}, "nu", "en"},
		{"fish", []string{"SHELL=/usr/bin/fish", "LANG=en_US.UTF-8"}, "fish", "en"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := runHuh(t, &fakeBackend{answer: "x"}, tt.env, "", "pwd")
			want := "<context>\nos: macOS 15.5\nshell: " + tt.wantShell + "\nanswer language: " + tt.wantLang + "\n</context>\n"
			if !strings.HasPrefix(r.calls[0].user, want) {
				t.Errorf("user message:\n%s\nwant prefix:\n%s", r.calls[0].user, want)
			}
		})
	}
}

func TestPipedStdinIsReadAndTrimmed(t *testing.T) {
	r := runHuh(t, &fakeBackend{answer: "x"}, zshEnglish, "\n  for f in *; do\n  echo $f\ndone \n\n")
	if r.code != 0 {
		t.Fatalf("exit %d, stderr %q", r.code, r.stderr)
	}
	if want := "<command>\nfor f in *; do\n  echo $f\ndone\n</command>"; !strings.HasSuffix(r.calls[0].user, want) {
		t.Errorf("user message:\n%s\nwant suffix:\n%s", r.calls[0].user, want)
	}
}

func TestEmptyInputPrintsUsageAndExits2(t *testing.T) {
	tests := []struct {
		name  string
		stdin string
		args  []string
	}{
		{"empty stdin", "", nil},
		{"whitespace stdin", " \n\t\n", nil},
		{"empty argument", "ls", []string{""}},
		{"whitespace arguments", "ls", []string{" ", "\t"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := runHuh(t, &fakeBackend{answer: "x"}, zshEnglish, tt.stdin, tt.args...)
			if r.code != 2 {
				t.Errorf("exit %d, want 2", r.code)
			}
			if !strings.Contains(r.stderr, "Usage: huh") {
				t.Errorf("stderr = %q, want usage", r.stderr)
			}
			if r.stdout != "" {
				t.Errorf("stdout = %q, want nothing", r.stdout)
			}
			if len(r.calls) != 0 {
				t.Errorf("%d Backend calls, want 0", len(r.calls))
			}
		})
	}
}

func TestBackendErrorPrintsThreeLinesAndExits1(t *testing.T) {
	b := &fakeBackend{err: &core.Error{
		What:   "couldn't get an answer from the Anthropic API.",
		Detail: "anthropic: 401 invalid x-api-key\nsecond line",
		Next:   "Check your key.",
	}}
	r := runHuh(t, b, zshEnglish, "", "ls")
	if r.code != 1 {
		t.Errorf("exit %d, want 1", r.code)
	}
	want := "huh: couldn't get an answer from the Anthropic API.\n  anthropic: 401 invalid x-api-key\n  second line\nCheck your key.\n"
	if r.stderr != want {
		t.Errorf("stderr:\n%s\nwant:\n%s", r.stderr, want)
	}
	if r.stdout != "" {
		t.Errorf("stdout = %q, want nothing", r.stdout)
	}
}

func TestErrorWithoutNextStepPrintsTwoLines(t *testing.T) {
	b := &fakeBackend{err: &core.Error{What: "couldn't get an answer from the Anthropic API.", Detail: "overloaded"}}
	r := runHuh(t, b, zshEnglish, "", "ls")
	if want := "huh: couldn't get an answer from the Anthropic API.\n  overloaded\n"; r.stderr != want {
		t.Errorf("stderr:\n%s\nwant:\n%s", r.stderr, want)
	}
}

func TestHelpShowsSingleQuotedExamplesAndBareUse(t *testing.T) {
	r := runHuh(t, &fakeBackend{}, zshEnglish, "", "--help")
	if r.code != 0 {
		t.Errorf("exit %d, want 0", r.code)
	}
	for _, want := range []string{"huh 'find . -name \"*.log\" | xargs rm'", "Run huh bare"} {
		if !strings.Contains(r.stdout, want) {
			t.Errorf("help lacks %q:\n%s", want, r.stdout)
		}
	}
	if len(r.calls) != 0 {
		t.Errorf("%d Backend calls, want 0", len(r.calls))
	}
}

func TestVersion(t *testing.T) {
	r := runHuh(t, &fakeBackend{}, zshEnglish, "", "--version")
	if r.code != 0 || !strings.HasPrefix(r.stdout, "huh ") || len(r.calls) != 0 {
		t.Errorf("exit %d, stdout %q, %d calls", r.code, r.stdout, len(r.calls))
	}
}

func TestBareHuhOnATTYAsksForTheCommand(t *testing.T) {
	r := run(t, core.Huh, &fakeBackend{answer: "Shows the time."}, onATTY, nil, "date -u\r")
	if r.code != 0 {
		t.Fatalf("exit %d, stderr %q", r.code, r.stderr)
	}
	if !strings.Contains(r.stderr, "Which command should I explain?") {
		t.Errorf("stderr lacks the prompt: %q", r.stderr)
	}
	if !strings.HasSuffix(r.calls[0].user, "<command>\ndate -u\n</command>") {
		t.Errorf("user message:\n%s", r.calls[0].user)
	}
	if r.stdout != "Shows the time.\n" {
		t.Errorf("stdout = %q", r.stdout)
	}
}

func TestEmptyAnswerAtThePromptPrintsUsage(t *testing.T) {
	r := run(t, core.Huh, &fakeBackend{}, onATTY, nil, "  \r")
	if r.code != 2 || !strings.Contains(r.stderr, "Usage: huh") || len(r.calls) != 0 {
		t.Errorf("exit %d, stderr %q, %d calls", r.code, r.stderr, len(r.calls))
	}
}

func TestEscOrCtrlCAtThePromptExits130(t *testing.T) {
	for name, key := range map[string]string{"Esc": "\x1b", "Ctrl-C": "\x03"} {
		t.Run(name, func(t *testing.T) {
			r := run(t, core.Huh, &fakeBackend{}, onATTY, nil, "ls"+key)
			if r.code != 130 {
				t.Errorf("exit %d, want 130; stderr %q", r.code, r.stderr)
			}
			if r.stdout != "" || len(r.calls) != 0 {
				t.Errorf("stdout %q, %d calls; want none", r.stdout, len(r.calls))
			}
		})
	}
}

const markdown = "Lists **all** files.\n\n- `-l`: long format"

func TestTTYStdoutGetsRenderedMarkdown(t *testing.T) {
	r := run(t, core.Huh, &fakeBackend{answer: markdown}, core.Process{StdoutTTY: true, Env: zshEnglish}, []string{"ls", "-l"})
	if r.code != 0 {
		t.Fatalf("exit %d, stderr %q", r.code, r.stderr)
	}
	if !strings.Contains(r.stdout, darkText) {
		t.Errorf("stdout lacks glamour's dark style %q:\n%q", darkText, r.stdout)
	}
	plain := ansi.Strip(r.stdout)
	if strings.Contains(plain, "**") || !strings.Contains(plain, "Lists all files.") || !strings.Contains(plain, "•") || strings.Contains(plain, "- `-l`") {
		t.Errorf("stdout isn't rendered markdown:\n%s", plain)
	}
	if r.stderr != "" {
		t.Errorf("stderr = %q, want nothing", r.stderr)
	}
}

func TestNonTTYStdoutGetsRawMarkdown(t *testing.T) {
	r := run(t, core.Huh, &fakeBackend{answer: markdown}, core.Process{StderrTTY: true, Env: zshEnglish}, []string{"ls", "-l"})
	if r.code != 0 || r.stdout != markdown+"\n" {
		t.Errorf("exit %d, stdout %q; want the raw markdown", r.code, r.stdout)
	}
}

func TestStyleFollowsBackgroundGLAMOUR_STYLEAndNO_COLOR(t *testing.T) {
	tests := []struct {
		name string
		dark bool
		env  []string
		want string // a style's text color, or "" for no ANSI codes at all
	}{
		{"dark background", true, nil, darkText},
		{"light background", false, nil, lightText},
		{"GLAMOUR_STYLE over a dark background", true, []string{"GLAMOUR_STYLE=light"}, lightText},
		{"GLAMOUR_STYLE over a light background", false, []string{"GLAMOUR_STYLE=dark"}, darkText},
		{"NO_COLOR", true, []string{"NO_COLOR=1"}, ""},
		{"NO_COLOR over GLAMOUR_STYLE", true, []string{"NO_COLOR=yes", "GLAMOUR_STYLE=dark"}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := run(t, core.Huh, &fakeBackend{answer: markdown}, core.Process{
				StdoutTTY: true,
				Env:       append(tt.env, zshEnglish...),
				Dark:      func(io.Writer) bool { return tt.dark },
			}, []string{"ls", "-l"})
			if r.code != 0 {
				t.Fatalf("exit %d, stderr %q", r.code, r.stderr)
			}
			if !strings.Contains(r.stdout, "•") {
				t.Errorf("stdout isn't rendered:\n%s", r.stdout)
			}
			switch {
			case tt.want == "" && strings.Contains(r.stdout, "\x1b"):
				t.Errorf("stdout has ANSI codes:\n%q", r.stdout)
			case tt.want != "" && !strings.Contains(r.stdout, tt.want):
				t.Errorf("stdout lacks %q:\n%q", tt.want, r.stdout)
			}
		})
	}
}

func TestATerminalWithoutColorsIsNotAskedForItsBackground(t *testing.T) {
	r := run(t, core.Huh, &fakeBackend{answer: markdown}, core.Process{
		StdoutTTY: true,
		Env:       []string{"SHELL=/bin/zsh", "TERM=dumb"},
		Dark:      func(io.Writer) bool { t.Error("asked the terminal for its background"); return true },
	}, []string{"ls"})
	if r.code != 0 || !strings.Contains(r.stdout, "•") || strings.Contains(r.stdout, "\x1b") {
		t.Errorf("exit %d, stdout %q; want it rendered without ANSI codes", r.code, r.stdout)
	}
}

func TestErrorsAreStyledOnATTYUnlessNO_COLOR(t *testing.T) {
	tests := []struct {
		name, noColor, want string
	}{
		{"styled", "", "\x1b[1;31mhuh:\x1b[m couldn't get an answer from the Anthropic API.\n" +
			"\x1b[2m  model: nope\x1b[m\n\x1b[2m  second line\x1b[m\n" +
			"HOWHUH_MODEL is \x1b[1m`x`\x1b[m; unset it or run \x1b[1m`claude update`\x1b[m.\n"},
		{"NO_COLOR", "1", "huh: couldn't get an answer from the Anthropic API.\n" +
			"  model: nope\n  second line\n" +
			"HOWHUH_MODEL is `x`; unset it or run `claude update`.\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := run(t, core.Huh, &fakeBackend{err: &core.Error{
				What:   "couldn't get an answer from the Anthropic API.",
				Detail: "model: nope\nsecond line",
				Next:   "HOWHUH_MODEL is `x`; unset it or run `claude update`.",
			}}, core.Process{
				StderrTTY: true,
				Env:       []string{"SHELL=/bin/zsh", "TERM=xterm-256color", "NO_COLOR=" + tt.noColor},
			}, []string{"ls"})
			if r.code != 1 {
				t.Errorf("exit %d, want 1", r.code)
			}
			// After the spinner's terminal codes.
			if !strings.HasSuffix(r.stderr, tt.want) {
				t.Errorf("stderr:\n%q\nwant:\n%q", r.stderr, tt.want)
			}
		})
	}
}

func TestUnknownGLAMOUR_STYLEFails(t *testing.T) {
	r := run(t, core.Huh, &fakeBackend{answer: markdown}, core.Process{
		StdoutTTY: true, Env: append([]string{"GLAMOUR_STYLE=nope"}, zshEnglish...),
	}, []string{"ls"})
	if r.code != 1 || !strings.HasPrefix(r.stderr, "huh: couldn't render the explanation.\n") || !strings.Contains(r.stderr, "GLAMOUR_STYLE") {
		t.Errorf("exit %d, stderr %q", r.code, r.stderr)
	}
}

// funcBackend answers with its function.
type funcBackend func(ctx context.Context) (string, error)

func (f funcBackend) Ask(ctx context.Context, _, _ string, _ map[string]any) (string, error) {
	return f(ctx)
}

func TestSpinnerShowsOnATTYStderrWhileWaiting(t *testing.T) {
	slow := funcBackend(func(context.Context) (string, error) {
		time.Sleep(300 * time.Millisecond)
		return "Lists files.", nil
	})
	r := run(t, core.Huh, slow, core.Process{StderrTTY: true, Env: zshEnglish}, []string{"ls"})
	if r.code != 0 || r.stdout != "Lists files.\n" {
		t.Fatalf("exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
	}
	// A buffer has no window size, so bubbletea draws no frame; hiding the
	// cursor is what's left of the spinner.
	if !strings.Contains(r.stderr, "\x1b[?25l") {
		t.Errorf("stderr lacks the spinner: %q", r.stderr)
	}
}

func TestCtrlCDuringTheSpinnerCancelsTheRequestAndExits130(t *testing.T) {
	for name, cmd := range map[string]func(context.Context, core.Backend, core.Process, []string) int{"How": core.How, "Huh": core.Huh} {
		t.Run(name, func(t *testing.T) {
			pr, pw, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { pr.Close(); pw.Close() })
			canceled := make(chan error, 1)
			hung := funcBackend(func(ctx context.Context) (string, error) {
				pw.WriteString("\x03") // the spinner is up, but draws nothing for run to wait for
				select {
				case <-ctx.Done():
					canceled <- ctx.Err()
				case <-time.After(3 * time.Second): // fail the test rather than hang it
				}
				return "", ctx.Err()
			})
			r := run(t, cmd, hung, core.Process{Stdin: pr, StdinTTY: true, StderrTTY: true, Env: zshEnglish}, []string{"ls"})
			if r.code != 130 || r.stdout != "" {
				t.Errorf("exit %d, stdout %q; want 130 and nothing", r.code, r.stdout)
			}
			select {
			case err := <-canceled:
				if !errors.Is(err, context.Canceled) {
					t.Errorf("request ctx err = %v", err)
				}
			case <-time.After(2 * time.Second):
				t.Error("the request wasn't canceled")
			}
		})
	}
}

func TestRefusalOrEmptyAnswerIsNoExplanation(t *testing.T) {
	tests := []struct {
		name string
		b    *fakeBackend
		want string
	}{
		{"empty answer", &fakeBackend{answer: " \n"},
			"huh: Claude gave no explanation for that.\nTry rephrasing the task.\n"},
		{"refusal with text", &fakeBackend{err: &core.Refusal{Text: "I can't help with that."}},
			"huh: Claude gave no explanation for that.\n  I can't help with that.\nTry rephrasing the task.\n"},
		{"refusal without text", &fakeBackend{err: &core.Refusal{}},
			"huh: Claude gave no explanation for that.\nTry rephrasing the task.\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := run(t, core.Huh, tt.b, core.Process{StdoutTTY: true, Env: zshEnglish}, []string{"ls"})
			if r.code != 1 || r.stdout != "" || r.stderr != tt.want {
				t.Errorf("exit %d, stdout %q, stderr:\n%s\nwant exit 1, no stdout, stderr:\n%s", r.code, r.stdout, r.stderr, tt.want)
			}
		})
	}
}

func TestCutOffShowsThePartialExplanationAndANoteAndExits1(t *testing.T) {
	tests := []struct {
		name string
		p    core.Process
		dim  bool
	}{
		{"plain on a pipe", core.Process{Env: zshEnglish}, false},
		{"dim on a TTY", core.Process{StderrTTY: true, Env: zshEnglish}, true},
		{"plain with NO_COLOR", core.Process{StderrTTY: true, Env: append([]string{"NO_COLOR=1"}, zshEnglish...)}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := run(t, core.Huh, &fakeBackend{answer: "Lists files in", err: core.ErrCutOff}, tt.p, []string{"ls"})
			if r.code != 1 || r.stdout != "Lists files in\n" || !strings.HasSuffix(ansi.Strip(r.stderr), "(explanation cut off)\n") {
				t.Errorf("exit %d, stdout %q, stderr %q; want 1, the partial text, the note", r.code, r.stdout, r.stderr)
			}
			if dim := strings.Contains(r.stderr, "\x1b[2m(explanation cut off)"); dim != tt.dim {
				t.Errorf("note dim = %v, want %v: %q", dim, tt.dim, r.stderr)
			}
		})
	}
}

func TestCutOffWithNothingSoFarIsNoExplanation(t *testing.T) {
	r := run(t, core.Huh, &fakeBackend{err: core.ErrCutOff}, core.Process{Env: zshEnglish}, []string{"ls"})
	if r.code != 1 || r.stdout != "" || r.stderr != "huh: Claude gave no explanation for that.\nTry rephrasing the task.\n" {
		t.Errorf("exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
	}
}
