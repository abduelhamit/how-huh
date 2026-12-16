package core

import (
	"context"
	_ "embed"
	"fmt"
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
	answer, err := b.Ask(ctx, huhPrompt, userMessage(p, "command", cmd), nil)
	if err != nil {
		return fail(p, "huh", err)
	}
	fmt.Fprintln(p.Stdout, answer)
	return 0
}
