// Command huh explains a shell command in plain language.
package main

import (
	"context"
	"os"

	"github.com/abduelhamit/how-huh/internal/claude"
	"github.com/abduelhamit/how-huh/internal/core"
)

func main() {
	os.Exit(core.Huh(context.Background(), claude.New(), core.OSProcess(), os.Args[1:]))
}
