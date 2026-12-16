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
	os.Exit(core.How(context.Background(), claude.NewAPI(), core.Process{
		Stdin:     os.Stdin,
		StdinTTY:  term.IsTerminal(os.Stdin.Fd()),
		Stdout:    os.Stdout,
		Stderr:    os.Stderr,
		StderrTTY: term.IsTerminal(os.Stderr.Fd()),
		Env:       os.Environ(),
		OS:        core.DetectOS(),
		Tools:     core.InstalledTools(),
	}, os.Args[1:]))
}
