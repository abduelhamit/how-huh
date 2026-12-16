package core

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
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

// How answers the task in args (or on stdin) with a bare command on stdout
// and returns the exit code.
func How(ctx context.Context, b Backend, p Process, args []string) int {
	task, code := input(p, "how", howUsage, "What do you want to do?", args)
	if task == "" {
		return code
	}
	tools := strings.Join(p.Tools, ", ")
	if tools == "" {
		// how.md reads a probed tool missing from the line as not installed, so
		// "none" says that of all of them, where an empty or missing line could
		// read as "not checked".
		tools = "none"
	}
	answer, err := b.Ask(ctx, howSystem, userMessage(p, "task", task, "installed tools: "+tools), commandSchema)
	var reply struct{ Command string }
	var refusal *Refusal
	detail := "" // the model's text, if any
	switch {
	case errors.As(err, &refusal):
		detail = refusal.Text
	case errors.Is(err, ErrCutOff): // the partial answer is a fragment of JSON
	case err != nil:
		return fail(p, "how", err)
	case json.Unmarshal([]byte(answer), &reply) != nil:
		detail = strings.TrimSpace(answer) // a gateway that ignored the schema
	}
	cmd := strings.TrimSpace(reply.Command)
	if cmd == "" {
		return fail(p, "how", &Error{What: "Claude gave no command for that.", Detail: detail, Next: "Try rephrasing the task."})
	}
	fmt.Fprintln(p.Stdout, cmd)
	return 0
}
