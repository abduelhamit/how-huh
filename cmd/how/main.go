// Command how answers a plain-language task with one shell command.
package main

import (
	"context"
	"os"

	"github.com/charmbracelet/x/term"

	"github.com/abduelhamit/how-huh/internal/claude"
	"github.com/abduelhamit/how-huh/internal/core"
)

func main() {
	os.Exit(core.How(context.Background(), claude.New(), core.Process{
		Stdin:     os.Stdin,
		StdinTTY:  term.IsTerminal(os.Stdin.Fd()),
		StdoutTTY: term.IsTerminal(os.Stdout.Fd()),
		StderrTTY: term.IsTerminal(os.Stderr.Fd()),
		Stdout:    os.Stdout,
		Stderr:    os.Stderr,
		Env:       os.Environ(),
		OS:        core.DetectOS(),
		Tools:     core.InstalledTools(),
		Parent:    core.ParentProcess(),
		Dark:      core.DarkBackground,
	}, os.Args[1:]))
}
