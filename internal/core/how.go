package core

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

// howPrompt is how.md from commit 3fc46e9 on prototype/system-prompts, unchanged.
//
//go:embed prompts/how.md
var howPrompt string

// probeList is the fixed list of extra tools How looks for on PATH. It also
// fills how.md, so a tool missing from installed tools isn't installed.
var probeList = strings.Fields("rg fd bat eza fzf tree jq yq sd watch pv parallel gsed gawk gdate gfind ggrep gxargs gtimeout " +
	"curl wget rsync brew apt dnf pacman zypper apk nix flatpak snap git gh docker podman kubectl python3 node " +
	"ffmpeg magick convert exiftool 7z zstd xclip xsel wl-copy")

// InstalledTools returns the tools from probeList found on PATH, in its order.
func InstalledTools() []string {
	var found []string
	for _, t := range probeList {
		if _, err := exec.LookPath(t); err == nil {
			found = append(found, t)
		}
	}
	return found
}

var howSystem = strings.Replace(howPrompt, "{{PROBE_LIST}}", strings.Join(probeList, ", "), 1)

// commandSchema is the JSON How asks for; an empty command means "no command".
var commandSchema = map[string]any{
	"type":                 "object",
	"properties":           map[string]any{"command": map[string]any{"type": "string"}},
	"required":             []string{"command"},
	"additionalProperties": false,
}

const howUsage = `Usage: how [task…]

Answers a plain-language task with one shell command.

Examples:
  how "find files over 100 MB"
  how "show which process listens on port 8080"
  pbpaste | how

Run how bare to type the task at a prompt, with no quoting.

Options:
  --help     Show this help
  --version  Show the version
`

// How answers the task in args (or on stdin) with a command, then shows its
// menu on a terminal, else prints the bare command on stdout. It returns the
// exit code.
func How(ctx context.Context, b Backend, p Process, args []string) int {
	task, code := input(p, "how", howUsage, "What do you want to do?", args)
	if task == "" {
		return code
	}
	cmd, code := command(ctx, b, p, []string{task})
	switch {
	case cmd == "":
		return code
	case p.StdinTTY && p.StdoutTTY: // never through /dev/tty
		return menu(ctx, b, p, []string{task}, cmd)
	}
	fmt.Fprintln(p.Stdout, cmd)
	return 0
}

// menu shows cmd and How's actions on stderr until one ends How, and returns
// the exit code. exchange is what cmd answers: the task, then each earlier
// command and refinement in turn.
func menu(ctx context.Context, b Backend, p Process, exchange []string, cmd string) int {
	for {
		fmt.Fprintln(p.Stderr, cmd)
		var choice string
		err := form(p, huh.NewSelect[string]().Title("What now?").Options(
			huh.NewOption("Run it", "run"),
			huh.NewOption("Copy to clipboard", "copy"),
			huh.NewOption("Revise", "revise"),
			huh.NewOption("Explain (Huh)", "explain"),
			huh.NewOption("Cancel", "cancel"),
		).Value(&choice))
		switch {
		case errors.Is(err, huh.ErrUserAborted):
			return 130
		case err != nil:
			return fail(p, "how", &Error{What: "couldn't show the menu.", Detail: err.Error()})
		}
		switch choice {
		case "run":
			return run(p, cmd)
		case "cancel":
			return 130
		}
	}
}

// run runs cmd in a child $SHELL -c with How's stdio and reports its exit
// code. How then ends with that code, as the command would have, and doesn't
// return to the menu: the command's output is the answer.
func run(p Process, cmd string) int {
	shell := p.getenv("SHELL")
	if shell == "" {
		shell = "/bin/sh"
	}
	c := exec.Command(shell, "-c", cmd)
	c.Stdin, c.Stdout, c.Stderr, c.Env = p.Stdin, p.Stdout, p.Stderr, p.Env
	// Ctrl-C belongs to the command: How waits to report how it ended. Caught,
	// not ignored, as the child would inherit an ignored SIGINT.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	defer signal.Stop(sig)
	err := c.Run()
	if _, exited := err.(*exec.ExitError); err != nil && !exited {
		return fail(p, "how", &Error{What: "couldn't run the command.", Detail: err.Error()})
	}
	code := c.ProcessState.ExitCode()
	if ws, ok := c.ProcessState.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
		code = 128 + int(ws.Signal()) // as shells report it
	}
	say(p, lipgloss.NewStyle().Faint(true), fmt.Sprintf("Exit code %d.", code))
	return code
}

// command asks for How's command for exchange: the task, then each command
// and refinement in turn. An empty command comes with the exit code, after
// any error is shown.
func command(ctx context.Context, b Backend, p Process, exchange []string) (string, int) {
	tools := strings.Join(p.Tools, ", ")
	if tools == "" {
		// how.md reads a probed tool missing from the line as not installed, so
		// "none" says that of all of them, where an empty or missing line could
		// read as "not checked".
		tools = "none"
	}
	answer, err := ask(ctx, b, p, howSystem, userMessage(p, "task", exchange[0], "installed tools: "+tools), commandSchema)
	var reply struct{ Command string }
	var refusal *Refusal
	detail := "" // the model's text, if any
	switch {
	case errors.Is(err, tea.ErrInterrupted):
		return "", 130
	case errors.As(err, &refusal):
		detail = refusal.Text
	case errors.Is(err, ErrCutOff): // the partial answer is a fragment of JSON
	case err != nil:
		return "", fail(p, "how", err)
	case json.Unmarshal([]byte(answer), &reply) != nil:
		detail = strings.TrimSpace(answer) // a gateway that ignored the schema
	}
	cmd := strings.TrimSpace(reply.Command)
	if cmd == "" {
		return "", fail(p, "how", &Error{What: "Claude gave no command for that.", Detail: detail, Next: "Try rephrasing the task."})
	}
	return cmd, 0
}
