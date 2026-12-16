package core

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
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
	cmd, code := input(p, "huh", huhUsage, "Which command should I explain?", args)
	if cmd == "" {
		return code
	}
	answer, err := ask(ctx, b, p, huhPrompt, userMessage(p, "command", cmd), nil)
	var refusal *Refusal
	cutOff := errors.Is(err, ErrCutOff)
	switch {
	case errors.Is(err, tea.ErrInterrupted):
		return 130
	case errors.As(err, &refusal), (err == nil || cutOff) && strings.TrimSpace(answer) == "":
		detail := "" // the model's text, if any
		if refusal != nil {
			detail = refusal.Text
		}
		return fail(p, "huh", &Error{What: "Claude gave no explanation for that.", Detail: detail, Next: "Try rephrasing the task."})
	case err != nil && !cutOff:
		return fail(p, "huh", err)
	}
	if err := printMarkdown(p, p.Stdout, p.StdoutTTY, answer); err != nil {
		return fail(p, "huh", &Error{What: "couldn't render the explanation.", Detail: err.Error()})
	}
	if cutOff {
		w, color := styled(p, p.Stderr, p.StderrTTY)
		note := "(explanation cut off)"
		if color {
			note = lipgloss.NewStyle().Faint(true).Render(note)
		}
		fmt.Fprintln(w, note)
		return 1
	}
	return 0
}
