package core_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/abduelhamit/how-huh/internal/core"
)

// Keys that pick a menu action, from the top: Run it, Copy to clipboard,
// Revise, Explain (Huh), Cancel.
const (
	pickRun     = "\r"
	pickCopy    = "j\r"
	pickRevise  = "jj\r"
	pickExplain = "jjj\r"
	pickCancel  = "jjjj\r"
)

// runMenu runs How on a terminal, with task as its argument, and types each
// of keys into the form that's up, pausing so each lands in its own form.
func runMenu(t *testing.T, b *fakeBackend, env []string, keys ...string) result {
	t.Helper()
	return runMenuWith(t, b, true, env, []string{"list files by size"}, keys...)
}

// runMenuWith runs How with stdin on a terminal, as runMenu does, with args
// and the given stdout.
func runMenuWith(t *testing.T, b *fakeBackend, stdoutTTY bool, env, args []string, keys ...string) result {
	t.Helper()
	return runMenuAs(t, b, core.Process{StdoutTTY: stdoutTTY, Env: env, OS: "macOS 15.5"}, args, keys...)
}

// runMenuAs runs How as p, with stdin on a terminal, as runMenu does, and types
// keys into it.
func runMenuAs(t *testing.T, b *fakeBackend, p core.Process, args []string, keys ...string) result {
	t.Helper()
	// A file, not an io.Pipe: bubbletea can only stop reading a file when a
	// form ends, so an io.Pipe's reader would eat the next form's keys.
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pr.Close(); pw.Close() })
	go func() {
		for _, k := range keys {
			time.Sleep(150 * time.Millisecond)
			pw.WriteString(k)
		}
	}()
	var out, errb bytes.Buffer
	p.Stdin, p.StdinTTY, p.Stdout, p.Stderr = pr, true, &out, &errb
	code := core.How(context.Background(), b, p, args)
	return result{code, out.String(), errb.String(), b.calls}
}

func TestMenuShowsOnStderrOnlyWithATTYStdinAndStdout(t *testing.T) {
	r := runMenu(t, &fakeBackend{answer: `{"command":"ls -lS"}`}, zshEnglish, pickCancel)
	if r.stdout != "" {
		t.Errorf("stdout = %q, want nothing", r.stdout)
	}
	for _, want := range []string{"ls -lS", "What now?", "Run it", "Copy to clipboard", "Revise", "Explain (Huh)", "Cancel"} {
		if !strings.Contains(r.stderr, want) {
			t.Errorf("stderr lacks %q:\n%s", want, r.stderr)
		}
	}

	// A TTY stdout alone isn't enough: piped input gets the bare command.
	var out, errb bytes.Buffer
	code := core.How(context.Background(), &fakeBackend{answer: `{"command":"ls -lS"}`}, core.Process{
		Stdin: strings.NewReader(""), StdoutTTY: true, Stdout: &out, Stderr: &errb, Env: zshEnglish,
	}, []string{"list files by size"})
	if code != 0 || out.String() != "ls -lS\n" || errb.String() != "" {
		t.Errorf("piped stdin: exit %d, stdout %q, stderr %q; want the bare command", code, out.String(), errb.String())
	}
}

func TestCancelEscOrCtrlCInTheMenuRunsNothingAndExits130(t *testing.T) {
	for name, key := range map[string]string{"Cancel": pickCancel, "Esc": "\x1b", "Ctrl-C": "\x03"} {
		t.Run(name, func(t *testing.T) {
			b := &fakeBackend{answer: `{"command":"echo ran"}`}
			r := runMenu(t, b, zshEnglish, key)
			if r.code != 130 || r.stdout != "" || len(r.calls) != 1 {
				t.Errorf("exit %d, stdout %q, %d calls; want 130, nothing run, 1 call", r.code, r.stdout, len(r.calls))
			}
		})
	}
}

func TestCtrlCWhileHowWaitsCancelsTheRequestAndExits130(t *testing.T) {
	hung := funcBackend(func(ctx context.Context) (string, error) {
		select {
		case <-ctx.Done():
		case <-time.After(3 * time.Second): // fail the test rather than hang it
		}
		return "", ctx.Err()
	})
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pr.Close(); pw.Close() })
	go func() {
		time.Sleep(200 * time.Millisecond)
		pw.WriteString("\x03")
	}()
	var out, errb bytes.Buffer
	start := time.Now()
	code := core.How(context.Background(), hung, core.Process{
		Stdin: pr, StdinTTY: true, StderrTTY: true, Stdout: &out, Stderr: &errb, Env: zshEnglish,
	}, []string{"list files"})
	if code != 130 || out.String() != "" || time.Since(start) > 2*time.Second {
		t.Errorf("exit %d, stdout %q after %v; want 130 and nothing, at once", code, out.String(), time.Since(start))
	}
}

func TestRunItRunsTheCommandInAChildShellAndEndsWithItsExitCode(t *testing.T) {
	env := []string{"SHELL=/bin/bash", "LANG=en_US.UTF-8", "TERM=xterm-256color"}
	r := runMenu(t, &fakeBackend{answer: `{"command":"echo \"ran in $0\"; echo oops >&2; exit 3"}`}, env, pickRun)
	if r.code != 3 {
		t.Errorf("exit %d, want the command's 3", r.code)
	}
	if r.stdout != "ran in /bin/bash\n" {
		t.Errorf("stdout = %q, want the command's output from $SHELL", r.stdout)
	}
	if !strings.Contains(r.stderr, "oops\n") || !strings.HasSuffix(r.stderr, "Exit code 3.\n") {
		t.Errorf("stderr lacks the command's stderr or its exit code:\n%q", r.stderr)
	}
}

func TestCopyPutsTheCommandOnTheClipboardAndEndsHow(t *testing.T) {
	dir := t.TempDir()
	clip := filepath.Join(dir, "clipboard")
	// First on PATH, so it stands in for the real one on macOS and Linux.
	stub := "#!/bin/sh\n/bin/cat > '" + clip + "'\n"
	if err := os.WriteFile(filepath.Join(dir, "pbcopy"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	// sh, so no Shell wrapper offer follows
	shEnglish := []string{"SHELL=/bin/sh", "LANG=en_US.UTF-8", "TERM=xterm-256color"}
	r := runMenu(t, &fakeBackend{answer: `{"command":"ls -lS"}`}, shEnglish, pickCopy)
	if r.code != 0 || r.stdout != "" {
		t.Errorf("exit %d, stdout %q; want 0 and nothing", r.code, r.stdout)
	}
	if got, err := os.ReadFile(clip); err != nil || string(got) != "ls -lS" {
		t.Errorf("clipboard = %q, %v; want the command", got, err)
	}
	if !strings.HasSuffix(r.stderr, "Copied to the clipboard.\n") {
		t.Errorf("stderr doesn't say it copied:\n%q", r.stderr)
	}
}

func TestCopyWithoutAClipboardToolSaysSoAndReturnsToTheMenu(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	r := runMenu(t, &fakeBackend{answer: `{"command":"ls -lS"}`}, zshEnglish, pickCopy, "\x1b")
	if r.code != 130 {
		t.Errorf("exit %d, want 130 from Esc in the menu shown again", r.code)
	}
	want := "how: found no clipboard tool.\nInstall `wl-copy`, `xclip` or `xsel`, or pick another action.\nls -lS\n"
	if !strings.Contains(ansi.Strip(r.stderr), want) {
		t.Errorf("stderr lacks the error and the command again:\n%s", ansi.Strip(r.stderr))
	}
}

func TestReviseSendsTheWholeExchangeAndShowsTheNewCommand(t *testing.T) {
	b := &fakeBackend{replies: []reply{
		{answer: `{"command":"ls -lS"}`},
		{answer: `{"command":"ls -lhS | head -n 6"}`},
		{answer: `{"command":"ls -lhSA | head -n 6"}`},
	}}
	r := runMenu(t, b, zshEnglish, pickRevise, "only the 5 biggest\r", pickRevise, "include hidden files\r", pickCancel)
	if r.code != 130 || len(r.calls) != 3 {
		t.Fatalf("exit %d, %d calls; want 130 and 3; stderr:\n%s", r.code, len(r.calls), ansi.Strip(r.stderr))
	}
	want := "<context>\nos: macOS 15.5\nshell: zsh\nanswer language: en\ninstalled tools: none\n</context>\n<exchange>\n" +
		"<task>\nlist files by size\n</task>\n" +
		"<command>\nls -lS\n</command>\n" +
		"<refinement>\nonly the 5 biggest\n</refinement>\n" +
		"<command>\nls -lhS | head -n 6\n</command>\n" +
		"<refinement>\ninclude hidden files\n</refinement>\n" +
		"</exchange>"
	if r.calls[2].user != want {
		t.Errorf("user message:\n%s\nwant:\n%s", r.calls[2].user, want)
	}
	if r.calls[2].system != r.calls[0].system || r.calls[2].schema == nil {
		t.Errorf("Revise isn't asked like the first request")
	}
	stderr := ansi.Strip(r.stderr)
	if !strings.Contains(stderr, "What should change?") || !strings.Contains(stderr, "ls -lhSA | head -n 6\n") {
		t.Errorf("stderr lacks the question or the new command:\n%s", stderr)
	}
}

func TestAFailedReviseShowsTheErrorAndKeepsTheLastGoodCommand(t *testing.T) {
	b := &fakeBackend{replies: []reply{
		{answer: `{"command":"ls -lS"}`},
		{err: &core.Error{What: "couldn't get an answer from the Anthropic API.", Detail: "overloaded"}},
		{answer: `{"command":"ls -lhS"}`},
	}}
	r := runMenu(t, b, zshEnglish, pickRevise, "smaller\r", pickRevise, "human-readable\r", pickCancel)
	if r.code != 130 || len(r.calls) != 3 {
		t.Fatalf("exit %d, %d calls; want 130 and 3; stderr:\n%s", r.code, len(r.calls), ansi.Strip(r.stderr))
	}
	if want := "how: couldn't get an answer from the Anthropic API.\n  overloaded\nls -lS\n"; !strings.Contains(ansi.Strip(r.stderr), want) {
		t.Errorf("stderr lacks the error and then the last good command:\n%s", ansi.Strip(r.stderr))
	}
	if want := "<task>\nlist files by size\n</task>\n<command>\nls -lS\n</command>\n<refinement>\nhuman-readable\n</refinement>\n</exchange>"; !strings.HasSuffix(r.calls[2].user, want) {
		t.Errorf("the failed refinement stayed in the exchange:\n%s", r.calls[2].user)
	}
}

func TestExplainShowsHuhsExplanationOnStderrThenTheMenuAgain(t *testing.T) {
	b := &fakeBackend{replies: []reply{
		{answer: `{"command":"ls -lS"}`},
		{answer: "Lists files, biggest first."},
		{answer: `{"command":"ls -lhS"}`},
	}}
	r := runMenu(t, b, zshEnglish, pickExplain, pickRevise, "human-readable\r", pickCancel)
	if r.code != 130 || r.stdout != "" || len(r.calls) != 3 {
		t.Fatalf("exit %d, stdout %q, %d calls; want 130, nothing, 3", r.code, r.stdout, len(r.calls))
	}
	c := r.calls[1]
	if want := "<context>\nos: macOS 15.5\nshell: zsh\nanswer language: en\n</context>\n<command>\nls -lS\n</command>"; c.user != want {
		t.Errorf("Explain's user message:\n%s\nwant Huh's, with How's shell:\n%s", c.user, want)
	}
	if c.system != huhPrompt || c.schema != nil {
		t.Errorf("Explain isn't asked as Huh asks")
	}
	if !strings.Contains(ansi.Strip(r.stderr), "Lists files, biggest first.\nls -lS\n") {
		t.Errorf("stderr lacks the explanation, then the command again:\n%s", ansi.Strip(r.stderr))
	}
	if strings.Contains(r.calls[2].user, "biggest first") {
		t.Errorf("the explanation entered the Revise exchange:\n%s", r.calls[2].user)
	}
}

func TestAFailedExplainShowsTheErrorAndReturnsToTheMenu(t *testing.T) {
	b := &fakeBackend{replies: []reply{{answer: `{"command":"ls -lS"}`}, {err: &core.Refusal{}}}}
	r := runMenu(t, b, zshEnglish, pickExplain, pickCancel)
	want := "how: Claude gave no explanation for that.\nTry rephrasing the task.\nls -lS\n"
	if r.code != 130 || !strings.Contains(ansi.Strip(r.stderr), want) {
		t.Errorf("exit %d, stderr:\n%s\nwant 130 and:\n%s", r.code, ansi.Strip(r.stderr), want)
	}
}

// zshWrapped is the env How gets from the zsh Shell wrapper, with a captured
// stdout.
var zshWrapped = append([]string{"HOWHUH_WRAPPER=zsh"}, zshEnglish...)

func TestUnderTheWrapperPutOnPromptWritesOnlyTheCommandToStdout(t *testing.T) {
	b := &fakeBackend{replies: []reply{
		{answer: `{"command":"ls -lS"}`},
		{answer: "Lists files, biggest first."},
		{answer: `{"command":"ls -lhS"}`},
	}}
	r := runMenuWith(t, b, false, zshWrapped, []string{"list files by size"},
		pickExplain, pickRevise, "human-readable\r", pickRun)
	if r.code != 0 || r.stdout != "ls -lhS\n" || len(r.calls) != 3 {
		t.Fatalf("exit %d, stdout %q, %d calls; want 0, only the command, 3 calls; stderr:\n%s", r.code, r.stdout, len(r.calls), ansi.Strip(r.stderr))
	}
	stderr := ansi.Strip(r.stderr)
	for _, want := range []string{"Put on prompt", "Lists files, biggest first.", "What should change?"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr lacks %q:\n%s", want, stderr)
		}
	}
	if strings.Contains(stderr, "Run it") {
		t.Errorf("the menu offers Run it under the wrapper:\n%s", stderr)
	}
}

func TestUnderTheWrapperOnlyTheCommandGoesToStdout(t *testing.T) {
	for name, tt := range map[string]struct {
		b    *fakeBackend
		args []string
		code int
	}{
		"--help":       {&fakeBackend{}, []string{"--help"}, 0},
		"--version":    {&fakeBackend{}, []string{"--version"}, 0},
		"--shell-init": {&fakeBackend{}, []string{"--shell-init", "zsh"}, 0},
		"usage error":  {&fakeBackend{}, []string{"--shell-init", "sh"}, 2},
		"error":        {&fakeBackend{err: &core.Error{What: "couldn't get an answer from Claude Code."}}, []string{"list files"}, 1},
	} {
		t.Run(name, func(t *testing.T) {
			r := runMenuWith(t, tt.b, false, zshWrapped, tt.args)
			if r.code != tt.code || r.stdout != "" || r.stderr == "" {
				t.Errorf("exit %d, stdout %q, stderr %q; want %d, all on stderr", r.code, r.stdout, r.stderr, tt.code)
			}
		})
	}
}

func TestUnderTheWrapperTheContextShellIsTheWrappers(t *testing.T) {
	env := []string{"HOWHUH_WRAPPER=fish", "SHELL=/bin/zsh", "LANG=en_US.UTF-8", "TERM=xterm-256color"}
	b := &fakeBackend{replies: []reply{{answer: `{"command":"ls -lS"}`}, {answer: "Lists files."}}}
	r := runMenuWith(t, b, false, env, []string{"list files by size"}, pickExplain, pickCancel)
	if len(r.calls) != 2 {
		t.Fatalf("%d calls, want How's and Explain's; stderr:\n%s", len(r.calls), ansi.Strip(r.stderr))
	}
	for i, c := range r.calls {
		if !strings.Contains(c.user, "\nshell: fish\n") {
			t.Errorf("call %d's Context shell isn't HOWHUH_WRAPPER's:\n%s", i, c.user)
		}
	}
}
