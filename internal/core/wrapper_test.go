package core_test

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/abduelhamit/how-huh/internal/core"
)

// The Shell wrapper in real shells: each test starts a shell in tmux, sources
// how --shell-init with a fake how on PATH, types into it and reads the screen.

// need returns the path of a program these tests need. A missing one skips
// them, except in CI, which installs them all.
func need(t *testing.T, name string) string {
	t.Helper()
	path, err := exec.LookPath(name)
	if err != nil && os.Getenv("CI") != "" {
		t.Fatalf("%s isn't installed", name)
	}
	if err != nil {
		t.Skipf("needs %s", name)
	}
	return path
}

// bashVersion returns bash's version as major*100+minor, so 4.4 is 404.
func bashVersion(t *testing.T, bash string) int {
	t.Helper()
	out, err := exec.Command(bash, "-c", `echo $((BASH_VERSINFO[0]*100+BASH_VERSINFO[1]))`).Output()
	if err != nil {
		t.Fatal(err)
	}
	var v int
	fmt.Sscan(string(out), &v)
	return v
}

// newBash returns a bash 4.4 or later: on PATH, or Homebrew's on macOS,
// where /bin/bash is 3.2.
func newBash(t *testing.T) string {
	t.Helper()
	for _, bash := range []string{need(t, "bash"), "/opt/homebrew/bin/bash", "/usr/local/bin/bash"} {
		if _, err := os.Stat(bash); err == nil && bashVersion(t, bash) >= 404 {
			return bash
		}
	}
	if os.Getenv("CI") != "" {
		t.Fatal("found no bash 4.4 or later")
	}
	t.Skip("needs bash 4.4 or later")
	return ""
}

// shellInit returns how --shell-init shell, saved to a file to source.
func shellInit(t *testing.T, dir, shell string) string {
	t.Helper()
	var out, errb bytes.Buffer
	code := core.How(context.Background(), &fakeBackend{}, core.Process{Stdout: &out, Stderr: &errb}, []string{"--shell-init", shell})
	if code != 0 {
		t.Fatalf("--shell-init %s: exit %d, %s", shell, code, errb.String())
	}
	file := filepath.Join(dir, "wrapper."+shell)
	if err := os.WriteFile(file, out.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return file
}

// fakeHow is a how on PATH that logs how the wrapper called it, then prints
// the reply's command and exits with its code.
type fakeHow struct {
	t   *testing.T
	dir string
}

func newFakeHow(t *testing.T, dir string) fakeHow {
	t.Helper()
	bin := filepath.Join(dir, "bin")
	script := fmt.Sprintf(`#!/bin/sh
{ echo "HOWHUH_WRAPPER=$HOWHUH_WRAPPER"; for a; do echo "arg=$a"; done; } > '%[1]s/log'
cat '%[1]s/out'
exit "$(cat '%[1]s/code')"
`, dir)
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "how"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return fakeHow{t, dir}
}

// reply makes the next how print cmd (if any) and exit with code.
func (f fakeHow) reply(cmd string, code int) {
	f.t.Helper()
	if cmd != "" {
		cmd += "\n"
	}
	os.WriteFile(filepath.Join(f.dir, "out"), []byte(cmd), 0o644)
	os.WriteFile(filepath.Join(f.dir, "code"), []byte(fmt.Sprint(code)), 0o644)
}

// called returns how the last how was called: its HOWHUH_WRAPPER and args.
func (f fakeHow) called() string {
	b, _ := os.ReadFile(filepath.Join(f.dir, "log"))
	return string(b)
}

// tmuxShell is a shell running in a tmux session of its own.
type tmuxShell struct {
	t          *testing.T
	tmux, sock string
}

// startShell runs argv in tmux with the fake how first on PATH, then the
// source line, which must end by printing READY.
func startShell(t *testing.T, dir string, init string, argv ...string) tmuxShell {
	t.Helper()
	s := tmuxShell{t, need(t, "tmux"), fmt.Sprintf("how-huh-test-%d-%s", os.Getpid(), filepath.Base(argv[0]))}
	// screen is in every terminfo database; tmux-256color isn't.
	env := []string{"env", "TERM=screen", "PATH=" + filepath.Join(dir, "bin") + ":/usr/bin:/bin", "HOME=" + dir,
		"XDG_CONFIG_HOME=" + dir, "XDG_DATA_HOME=" + dir}
	args := append([]string{"-L", s.sock, "-f", "/dev/null", "new-session", "-d", "-x", "200", "-y", "50"}, env...)
	if out, err := exec.Command(s.tmux, append(args, argv...)...).CombinedOutput(); err != nil {
		t.Fatalf("tmux: %v\n%s", err, out)
	}
	t.Cleanup(func() { exec.Command(s.tmux, "-L", s.sock, "kill-server").Run() })
	s.typeLine(init)
	s.waitLine("READY")
	return s
}

// send types keys, as tmux send-keys names them.
func (s tmuxShell) send(keys ...string) {
	s.t.Helper()
	if out, err := exec.Command(s.tmux, append([]string{"-L", s.sock, "send-keys"}, keys...)...).CombinedOutput(); err != nil {
		s.t.Fatalf("tmux send-keys: %v\n%s", err, out)
	}
}

// typeLine types line literally, then Enter.
func (s tmuxShell) typeLine(line string) {
	s.t.Helper()
	s.send("-l", line)
	s.send("Enter")
}

// screen returns the pane's lines, without trailing blanks.
func (s tmuxShell) screen() []string {
	s.t.Helper()
	out, err := exec.Command(s.tmux, "-L", s.sock, "capture-pane", "-p").Output()
	if err != nil {
		s.t.Fatalf("tmux capture-pane: %v", err)
	}
	lines := strings.Split(strings.TrimRight(string(out), "\n "), "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " ")
	}
	return lines
}

// waitLine waits until a line on the screen reads line.
func (s tmuxShell) waitLine(line string) {
	s.t.Helper()
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		if slices.Contains(s.screen(), line) {
			return
		}
	}
	s.t.Fatalf("no line reads %q:\n%s", line, strings.Join(s.screen(), "\n"))
}

// lastLine waits until the last line on the screen reads line: the prompt
// with line's command on it.
func (s tmuxShell) lastLine(line string) {
	s.t.Helper()
	var screen []string
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		if screen = s.screen(); screen[len(screen)-1] == line {
			return
		}
	}
	s.t.Fatalf("the last line isn't %q:\n%s", line, strings.Join(screen, "\n"))
}

func TestShellWrapperInRealShells(t *testing.T) {
	shells := []struct {
		name, init, status string
		argv               func(t *testing.T) []string
	}{
		{"zsh", `PS1='$ '; source %s; echo READY`, "$?",
			func(t *testing.T) []string { return []string{need(t, "zsh"), "-f"} }},
		{"bash", `PS1='$ '; source %s; echo READY`, "$?",
			func(t *testing.T) []string { return []string{newBash(t), "--norc", "--noprofile", "-i"} }},
		{"fish", `function fish_prompt; echo -n '$ '; end; set -g fish_autosuggestion_enabled 0; source %s; echo READY`, "$status",
			func(t *testing.T) []string { return []string{need(t, "fish")} }},
	}
	for _, sh := range shells {
		t.Run(sh.name, func(t *testing.T) {
			argv := sh.argv(t)
			dir, err := filepath.EvalSymlinks(t.TempDir()) // so pwd prints it as is
			if err != nil {
				t.Fatal(err)
			}
			how := newFakeHow(t, dir)
			s := startShell(t, dir, fmt.Sprintf(sh.init, shellInit(t, dir, sh.name)), argv...)

			t.Run("the command lands on the prompt and runs in this shell", func(t *testing.T) {
				how.reply("cd "+dir, 0)
				s.typeLine("how go home")
				s.lastLine("$ cd " + dir)
				if want := "HOWHUH_WRAPPER=" + sh.name + "\narg=go\narg=home\n"; how.called() != want {
					t.Errorf("how was called with:\n%s\nwant:\n%s", how.called(), want)
				}
				s.send("Enter")
				s.typeLine("pwd")
				s.waitLine(dir)
			})

			t.Run("a failure fills nothing and passes the exit status through", func(t *testing.T) {
				how.reply("echo nope", 3)
				s.typeLine("how fail")
				s.typeLine("echo status=" + sh.status)
				s.waitLine("status=3")
			})

			t.Run("piped, how prints the bare command", func(t *testing.T) {
				how.reply("echo piped", 0)
				s.typeLine("how pipe it | cat")
				s.waitLine("echo piped")
				if want := "HOWHUH_WRAPPER=\narg=pipe\narg=it\n"; how.called() != want {
					t.Errorf("how was called with:\n%s\nwant:\n%s", how.called(), want)
				}
				s.typeLine("echo after")
				s.waitLine("after") // not "echo pipedecho after" on a filled prompt
			})

			t.Run("with the task piped in, how prints the bare command", func(t *testing.T) {
				how.reply("echo from-stdin", 0)
				s.typeLine("echo the task | how")
				s.waitLine("echo from-stdin") // no menu without a stdin TTY: nothing to fill
				if want := "HOWHUH_WRAPPER=\n"; how.called() != want {
					t.Errorf("how was called with:\n%s\nwant:\n%s", how.called(), want)
				}
				s.typeLine("echo after")
				s.waitLine("after")
			})

			if sh.name == "zsh" {
				t.Run("? and * reach how unglobbed", func(t *testing.T) {
					how.reply("", 0)
					s.typeLine("how what is my ip? and *.log")
					s.typeLine("echo status=$?")
					s.waitLine("status=0")
					if want := "HOWHUH_WRAPPER=zsh\narg=what\narg=is\narg=my\narg=ip?\narg=and\narg=*.log\n"; how.called() != want {
						t.Errorf("how was called with:\n%s\nwant:\n%s", how.called(), want)
					}
				})
			}

			if sh.name == "bash" {
				t.Run("Ctrl-C at the filled line runs nothing", func(t *testing.T) {
					ran := filepath.Join(dir, "ran")
					how.reply("touch "+ran, 0)
					s.typeLine("how make a file")
					s.lastLine("$ touch " + ran)
					s.send("C-c")
					s.typeLine("echo sane")
					s.waitLine("sane")
					if _, err := os.Stat(ran); err == nil {
						t.Errorf("the command ran")
					}
				})
			}
		})
	}
}

func TestShellWrapperForBashBefore44DefinesNothing(t *testing.T) {
	const bash = "/bin/bash" // macOS's is 3.2
	if _, err := os.Stat(bash); err != nil || bashVersion(t, bash) >= 404 {
		t.Skip("needs a bash before 4.4 at /bin/bash, as on macOS")
	}
	file := shellInit(t, t.TempDir(), "bash")
	out, err := exec.Command(bash, "--norc", "--noprofile", "-c", `source "$1"; type -t how; echo "done $?"`, "bash", file).CombinedOutput()
	if err != nil || string(out) != "done 1\n" {
		t.Errorf("sourcing the wrapper in bash %d gave %q, %v; want no how and no error", bashVersion(t, bash), out, err)
	}
}
