// PROTOTYPE, throwaway. Answers "What does How do after it answers?"
// (https://github.com/abduelhamit/how-huh/issues/4). Not How itself.
//
// Four variants of How's post-answer behavior, switched with HOW_VARIANT:
//
//	print   stdout only, nothing else
//	menu    menu: Run / Copy / Revise / Explain (Huh) / Cancel;
//	        with the shell wrapper, "Put on prompt" replaces "Run"
//	edit    command shown in an editable line; Enter runs it
//	buffer  needs the shell wrapper: command lands in the shell's prompt buffer
//
// The Backend is a canned stub. When stdout is not a TTY and no wrapper is
// present, every variant prints the bare command (pipe/script behavior).
package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
)

var (
	dim     = lipgloss.NewStyle().Faint(true)
	cmdBox  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("12")).Border(lipgloss.RoundedBorder()).Padding(0, 1)
	stateOf = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
)

// Canned Backend: first matching keyword wins.
var canned = []struct{ key, cmd, why string }{
	{"largest", "du -ah . | sort -rh | head -n 10", "Lists every file and folder under here with human-readable sizes, sorts them biggest first, and keeps the top 10."},
	{"node_modules", "find . -name node_modules -type d -prune -exec rm -rf {} +", "Finds every node_modules folder below here and deletes it with everything inside. Not reversible."},
	{"root", `cd "$(git rev-parse --show-toplevel)"`, "Changes the current directory to the top folder of the git repository you are in."},
	{"editor", "export EDITOR=nvim", "Sets the EDITOR variable to nvim for this shell and the programs it starts."},
	{"port", "lsof -nP -iTCP:3000 -sTCP:LISTEN", "Shows which process is listening on TCP port 3000."},
}

func backendHow(task string) (cmd, why string) {
	t := strings.ToLower(task)
	for _, c := range canned {
		if strings.Contains(t, c.key) {
			return c.cmd, c.why
		}
	}
	return fmt.Sprintf("echo %q", "stub has no canned answer for: "+task), "Prints a message. (Try: largest, node_modules, root, editor, port.)"
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "init" {
		printWrapper(os.Args[2:])
		return
	}
	task := strings.Join(os.Args[1:], " ")
	if task == "" {
		fmt.Fprintln(os.Stderr, "usage: how-proto <task in plain words>   |   how-proto init zsh|bash|fish")
		os.Exit(2)
	}
	variant := os.Getenv("HOW_VARIANT")
	if variant == "" {
		variant = "menu"
	}
	wrapper := os.Getenv("HOW_WRAPPER") // set by the shell wrapper from `init`
	cmd, why := backendHow(task)

	if !isTTY(os.Stdout) && wrapper == "" {
		fmt.Println(cmd)
		return
	}

	note(fmt.Sprintf("variant=%s  wrapper=%s  (HOW_VARIANT=print|menu|edit|buffer)", variant, or(wrapper, "none")))

	switch variant {
	case "print":
		fmt.Println(cmd)
	case "buffer":
		if wrapper == "" {
			fmt.Println(cmd)
			note(`no wrapper: install it with  eval "$(` + self() + ` init zsh)"`)
			return
		}
		fmt.Println(cmd) // the wrapper puts this into the prompt buffer
	case "edit":
		show(cmd)
		if err := ask(huh.NewInput().Title("Edit, then Enter to run (Esc/Ctrl-C cancels)").Value(&cmd)); err != nil {
			note("cancelled")
			return
		}
		run(cmd)
	case "menu":
		menu(task, cmd, why, wrapper != "")
	default:
		fmt.Fprintln(os.Stderr, "unknown HOW_VARIANT:", variant)
		os.Exit(2)
	}
}

func menu(task, cmd, why string, wrapped bool) {
	for {
		show(cmd)
		first := huh.NewOption("Run it", "run")
		if wrapped {
			first = huh.NewOption("Put on prompt (edit, then Enter)", "prompt")
		}
		var choice string
		err := ask(huh.NewSelect[string]().Title("What now?").Options(
			first,
			huh.NewOption("Copy to clipboard", "copy"),
			huh.NewOption("Revise", "revise"),
			huh.NewOption("Explain (Huh)", "explain"),
			huh.NewOption("Cancel", "cancel"),
		).Value(&choice))
		if err != nil {
			choice = "cancel"
		}
		switch choice {
		case "run":
			run(cmd)
			return
		case "prompt":
			fmt.Println(cmd)
			note("printed to stdout; the wrapper puts it on your prompt")
			return
		case "copy":
			copyText(cmd)
			return
		case "revise":
			var more string
			if ask(huh.NewInput().Title("What should change?").Value(&more)) != nil || more == "" {
				continue
			}
			task += " " + more
			cmd, why = backendHow(task)
			note("revised task: " + task)
		case "explain":
			fmt.Fprintln(os.Stderr, "\n"+why+"\n")
			note("Huh's explanation (stub); back to the menu")
		case "cancel":
			note("cancelled, nothing run")
			return
		}
	}
}

// run executes in a child shell, so cd/export cannot reach the user's shell.
func run(cmd string) {
	sh := or(os.Getenv("SHELL"), "/bin/sh")
	c := exec.Command(sh, "-c", cmd)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	err := c.Run()
	code := 0
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		code = ee.ExitCode()
	}
	wd, _ := os.Getwd()
	note(fmt.Sprintf("ran in a child %s, exit %d. Your shell's cwd is still %s; cd/export did not reach it, and it is not in your history.", filepath.Base(sh), code, wd))
}

func copyText(s string) {
	if p, err := exec.LookPath("pbcopy"); err == nil {
		c := exec.Command(p)
		c.Stdin = strings.NewReader(s)
		if c.Run() == nil {
			note("copied with pbcopy")
			return
		}
	}
	// OSC 52: works over SSH in terminals that allow it.
	fmt.Fprintf(os.Stderr, "\x1b]52;c;%s\x07", base64.StdEncoding.EncodeToString([]byte(s)))
	note("copied with OSC 52 (terminal must allow it)")
}

func printWrapper(args []string) {
	bin := self()
	switch or(strings.Join(args, ""), "zsh") {
	case "zsh":
		fmt.Printf(`how() {
  local cmd
  cmd=$(HOW_WRAPPER=zsh %q "$@") || return
  [[ -n $cmd ]] && print -z -- "$cmd"
}
`, bin)
	case "bash":
		// macOS ships bash 3.2: no `read -i`, and a plain function cannot fill the next prompt.
		fmt.Printf(`how() {
  local cmd line
  cmd=$(HOW_WRAPPER=bash %q "$@") || return
  [ -n "$cmd" ] || return 0
  if [ "${BASH_VERSINFO[0]}" -ge 4 ]; then
    read -e -i "$cmd" -p '> ' line || return
    history -s -- "$line"
    eval -- "$line"
  else
    history -s -- "$cmd"
    printf 'bash %%s: press Up to edit and run: %%s\n' "$BASH_VERSION" "$cmd" >&2
  fi
}
`, bin)
	case "fish":
		// UNTESTED (no fish here): whether commandline -r from a plain function survives to the next prompt.
		fmt.Printf(`function how
    set -l cmd (HOW_WRAPPER=fish %s $argv | string collect); or return
    test -n "$cmd"; and commandline -r -- $cmd
end
`, bin)
	}
}

func ask(f huh.Field) error {
	return huh.NewForm(huh.NewGroup(f)).WithOutput(os.Stderr).WithShowHelp(false).Run()
}

func show(cmd string) { fmt.Fprintln(os.Stderr, cmdBox.Render(cmd)) }
func note(s string)   { fmt.Fprintln(os.Stderr, stateOf.Render("[proto] ")+dim.Render(s)) }
func or(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func isTTY(f *os.File) bool {
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

func self() string {
	p, _ := os.Executable()
	return p
}
