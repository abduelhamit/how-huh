package core_test

import (
	"bytes"
	"context"
	_ "embed"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/abduelhamit/how-huh/internal/core"
)

//go:embed prompts/huh.md
var huhPrompt string

type call struct {
	system, user string
	schema       map[string]any
}

// fakeBackend records each Ask and replies with a scripted answer or error.
type fakeBackend struct {
	calls  []call
	answer string
	err    error
}

func (f *fakeBackend) Ask(_ context.Context, system, user string, schema map[string]any) (string, error) {
	f.calls = append(f.calls, call{system, user, schema})
	return f.answer, f.err
}

type result struct {
	code           int
	stdout, stderr string
	calls          []call
}

// runHuh runs Huh the way main does, on a non-TTY stdin holding stdin.
func runHuh(t *testing.T, b *fakeBackend, env []string, stdin string, args ...string) result {
	t.Helper()
	var out, errb bytes.Buffer
	code := core.Huh(context.Background(), b, core.Process{
		Stdin:  strings.NewReader(stdin),
		Stdout: &out,
		Stderr: &errb,
		Env:    env,
		OS:     "macOS 15.5",
	}, args)
	return result{code, out.String(), errb.String(), b.calls}
}

var zshEnglish = []string{"SHELL=/bin/zsh", "LANG=en_US.UTF-8"}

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

// runHuhAtPrompt runs bare Huh on a TTY stdin and types keys into its prompt.
func runHuhAtPrompt(t *testing.T, b *fakeBackend, keys ...string) result {
	t.Helper()
	return runAtPrompt(t, core.Huh, b, keys...)
}

// runAtPrompt runs bare How or Huh on a TTY stdin and types keys into its
// prompt, pausing between them so a lone Esc isn't read as an escape sequence.
func runAtPrompt(t *testing.T, run func(context.Context, core.Backend, core.Process, []string) int, b *fakeBackend, keys ...string) result {
	t.Helper()
	pr, pw := io.Pipe()
	go func() {
		for _, k := range keys {
			time.Sleep(50 * time.Millisecond)
			pw.Write([]byte(k))
		}
	}()
	t.Cleanup(func() { pw.Close() })
	var out, errb bytes.Buffer
	code := run(context.Background(), b, core.Process{
		Stdin:    pr,
		StdinTTY: true,
		Stdout:   &out,
		Stderr:   &errb,
		Env:      zshEnglish,
		OS:       "macOS 15.5",
	}, nil)
	return result{code, out.String(), errb.String(), b.calls}
}

func TestBareHuhOnATTYAsksForTheCommand(t *testing.T) {
	r := runHuhAtPrompt(t, &fakeBackend{answer: "Shows the time."}, "date -u", "\r")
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
	r := runHuhAtPrompt(t, &fakeBackend{}, "  ", "\r")
	if r.code != 2 || !strings.Contains(r.stderr, "Usage: huh") || len(r.calls) != 0 {
		t.Errorf("exit %d, stderr %q, %d calls", r.code, r.stderr, len(r.calls))
	}
}

func TestEscOrCtrlCAtThePromptExits130(t *testing.T) {
	for name, key := range map[string]string{"Esc": "\x1b", "Ctrl-C": "\x03"} {
		t.Run(name, func(t *testing.T) {
			r := runHuhAtPrompt(t, &fakeBackend{}, "ls", key)
			if r.code != 130 {
				t.Errorf("exit %d, want 130; stderr %q", r.code, r.stderr)
			}
			if r.stdout != "" || len(r.calls) != 0 {
				t.Errorf("stdout %q, %d calls; want none", r.stdout, len(r.calls))
			}
		})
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
			var out, errb bytes.Buffer
			code := core.Huh(context.Background(), &fakeBackend{err: &core.Error{
				What:   "couldn't get an answer from the Anthropic API.",
				Detail: "model: nope\nsecond line",
				Next:   "HOWHUH_MODEL is `x`; unset it or run `claude update`.",
			}}, core.Process{
				Stdin:     strings.NewReader(""),
				Stdout:    &out,
				Stderr:    &errb,
				StderrTTY: true,
				Env:       []string{"SHELL=/bin/zsh", "TERM=xterm-256color", "NO_COLOR=" + tt.noColor},
				OS:        "macOS 15.5",
			}, []string{"ls"})
			if code != 1 {
				t.Errorf("exit %d, want 1", code)
			}
			if errb.String() != tt.want {
				t.Errorf("stderr:\n%q\nwant:\n%q", errb.String(), tt.want)
			}
		})
	}
}
