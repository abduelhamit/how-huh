package core

import (
	"context"
	_ "embed"
	"fmt"
	"strings"
)

// huhPrompt is huh.md from commit 3fc46e9 on prototype/system-prompts, unchanged.
//
//go:embed prompts/huh.md
var huhPrompt string

// Huh explains the command in args (or on stdin) and returns the exit code.
func Huh(ctx context.Context, b Backend, p Process, args []string) int {
	cmd := strings.Join(args, " ")
	answer, err := b.Ask(ctx, huhPrompt, userMessage(p, "command", cmd), nil)
	if err != nil {
		return 1
	}
	fmt.Fprintln(p.Stdout, answer)
	return 0
}
