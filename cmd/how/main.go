// Command how answers a plain-language task with one shell command.
package main

import (
	"context"
	"os"

	"github.com/abduelhamit/how-huh/internal/claude"
	"github.com/abduelhamit/how-huh/internal/core"
)

func main() {
	p := core.OSProcess()
	p.Tools, p.Parent = core.InstalledTools(), core.ParentProcess
	os.Exit(core.How(context.Background(), claude.New(), p, os.Args[1:]))
}
