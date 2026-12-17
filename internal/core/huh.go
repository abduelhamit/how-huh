package core

import (
	"context"
	_ "embed"
	"errors"
	"io"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// huhPrompt is huh.md from commit 3fc46e9 on prototype/system-prompts, plus the
// rule against guessing how a command fails, which halved wrong GNU sed facts.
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
	if about(p, "huh", huhUsage, args) {
		return 0
	}
	cmd, code := input(p, "huh", huhUsage, "Which command should I explain?", args)
	if cmd == "" {
		return code
	}
	return explain(ctx, b, p, "huh", cmd, p.Stdout, p.StdoutTTY)
}

// explain prints Huh's explanation of cmd to w, rendered when tty, and
// returns Huh's exit code. Errors are shown with prog as their prefix.
func explain(ctx context.Context, b Backend, p Process, prog, cmd string, w io.Writer, tty bool) int {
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
		return fail(p, prog, &Error{What: "Claude gave no explanation for that.", Detail: detail, Next: "Try rephrasing the task."})
	case err != nil && !cutOff:
		return fail(p, prog, err)
	}
	if err := printMarkdown(p, w, tty, answer); err != nil {
		return fail(p, prog, &Error{What: "couldn't render the explanation.", Detail: err.Error()})
	}
	if cutOff {
		say(p, "(explanation cut off)")
		return 1
	}
	return 0
}
