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
	code := core.How(context.Background(), b, core.Process{
		Stdin:     pr,
		StdinTTY:  true,
		StdoutTTY: true,
		Stdout:    &out,
		Stderr:    &errb,
		Env:       env,
		OS:        "macOS 15.5",
	}, []string{"list files by size"})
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

	r := runMenu(t, &fakeBackend{answer: `{"command":"ls -lS"}`}, zshEnglish, pickCopy)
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
