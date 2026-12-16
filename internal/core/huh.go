package core

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

// huhPrompt is huh.md from commit 3fc46e9 on prototype/system-prompts, unchanged.
//
//go:embed prompts/huh.md
var huhPrompt string

const huhUsage = `Usage: huh [command…]

Explains a shell command in plain language.

Examples:
  huh 'find . -name "*.log" | xargs rm'
  huh 'tar -xzf backup.tgz -C /tmp'
  pbpaste | huh

Run huh bare to paste the command at a prompt, with no quoting.

Options:
  --help     Show this help
  --version  Show the version
`

// Huh explains the command in args (or on stdin) and returns the exit code.
func Huh(ctx context.Context, b Backend, p Process, args []string) int {
	if len(args) == 1 {
		switch args[0] {
		case "--help":
			fmt.Fprint(p.Stdout, huhUsage)
			return 0
		case "--version":
			fmt.Fprintln(p.Stdout, "huh", Version())
			return 0
		}
	}
	cmd := strings.Join(args, " ")
	switch {
	case len(args) > 0:
	case p.StdinTTY:
		in, err := prompt(p, "Which command should I explain?")
		if errors.Is(err, huh.ErrUserAborted) {
			return 130
		}
		if err != nil {
			return fail(p, "huh", &Error{What: "couldn't show the prompt.", Detail: err.Error()})
		}
		cmd = in
	default:
		in, err := io.ReadAll(p.Stdin)
		if err != nil {
			return fail(p, "huh", &Error{What: "couldn't read the command from stdin.", Detail: err.Error()})
		}
		cmd = string(in)
	}
	cmd = strings.TrimSpace(cmd)
	if cmd == "" {
		fmt.Fprint(p.Stderr, huhUsage)
		return 2
	}
	answer, err := ask(ctx, b, p, huhPrompt, userMessage(p, "command", cmd), nil)
	cutOff := errors.Is(err, ErrCutOff)
	switch {
	case errors.Is(err, tea.ErrInterrupted):
		return 130
	case errors.Is(err, ErrRefused), (err == nil || cutOff) && strings.TrimSpace(answer) == "":
		return fail(p, "huh", &Error{What: "Claude gave no explanation for that.", Detail: strings.TrimSpace(answer), Next: "Try rephrasing the task."})
	case err != nil && !cutOff:
		return fail(p, "huh", err)
	}
	if err := printMarkdown(p, p.Stdout, p.StdoutTTY, answer); err != nil {
		return fail(p, "huh", &Error{What: "couldn't render the explanation.", Detail: err.Error()})
	}
	if cutOff {
		note := "(explanation cut off)"
		if p.StderrTTY && p.getenv("NO_COLOR") == "" {
			note = lipgloss.NewStyle().Faint(true).Render(note)
		}
		fmt.Fprintln(p.Stderr, note)
		return 1
	}
	return 0
}
