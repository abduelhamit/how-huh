package claude

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"

	"github.com/abduelhamit/how-huh/internal/core"
)

// Code is the Claude Code Route: the user's own installed, logged-in Claude
// Code, run hardened (ADR 0001). It never touches a credential.
type Code struct {
	model, effort string
}

// NewCode builds the Claude Code Route with model and effort verbatim, or
// defaultModel and defaultEffort when they're empty.
func NewCode(model, effort string) *Code {
	return &Code{model: cmp.Or(model, defaultModel), effort: cmp.Or(effort, string(defaultEffort))}
}

func (c *Code) Ask(ctx context.Context, system, user string, schema map[string]any) (string, error) {
	if err := checkVersion(ctx); err != nil {
		return "", err
	}
	// The order is load-bearing: --tools takes a list, so the user message
	// must not follow it.
	args := []string{"-p", "--safe-mode", "--setting-sources", "user", "--strict-mcp-config", "--tools", "",
		"--no-session-persistence", "--output-format", "json", "--model", c.model, "--effort", c.effort,
		"--system-prompt", system}
	if schema != nil {
		js, err := json.Marshal(schema)
		if err != nil {
			return "", codeError(err.Error())
		}
		args = append(args, "--json-schema", string(js))
	}
	// No "--" before it: it always starts with <context>, so it can't read as
	// a flag, and ADR 0001 fixes the exact argv.
	args = append(args, user)
	cmd := exec.CommandContext(ctx, "claude", args...)
	cmd.Env = env() // Stdin stays nil, so claude -p doesn't wait for it
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	var r struct {
		IsError          bool            `json:"is_error"`
		Result           string          `json:"result"`
		Errors           []string        `json:"errors"`
		StructuredOutput json.RawMessage `json:"structured_output"`
	}
	if jsonErr := json.Unmarshal(out, &r); jsonErr != nil {
		detail := strings.TrimSpace(stderr.String())
		if cmd.ProcessState == nil { // it didn't start
			detail = err.Error()
		} else {
			detail = strings.TrimSpace(detail + "\nexit code " + strconv.Itoa(cmd.ProcessState.ExitCode()))
		}
		return "", codeError(detail)
	}
	// Branch on is_error alone: subtype says success on failures too.
	if r.IsError {
		if r.Result == "" { // the error arm has errors instead
			r.Result = strings.Join(r.Errors, "\n")
		}
		return "", codeError(r.Result)
	}
	// Claude Code warns on stderr and answers anyway, as for an unknown
	// --effort it replaces with its own, so any stderr fails the run.
	if s := strings.TrimSpace(stderr.String()); s != "" {
		return "", codeError(s)
	}
	if schema == nil {
		return r.Result, nil
	}
	// Claude Code leaves structured_output out when Claude declined, even on
	// exit 0, so its absence means no command.
	if len(r.StructuredOutput) == 0 || string(r.StructuredOutput) == "null" {
		return "", &core.Refusal{Text: r.Result}
	}
	return string(r.StructuredOutput), nil
}

// minVersion is the first Claude Code whose --setting-sources keeps a
// project's settings env out (ADR 0001).
var minVersion = []int{2, 1, 314}

var floor = fmt.Sprintf("%d.%d.%d", minVersion[0], minVersion[1], minVersion[2])

// checkVersion fails unless claude --version is at least minVersion. An
// older Claude Code would ignore the hardening, so there's no fallback.
func checkVersion(ctx context.Context) error {
	cmd := exec.CommandContext(ctx, "claude", "--version")
	cmd.Env = env()
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	e := &core.Error{What: "Claude Code is too old; How and Huh need " + floor + " or later.",
		Next: "Run `claude update`, or set ANTHROPIC_API_KEY."}
	v := make([]int, 3)
	// Output is like "2.1.332 (Claude Code)".
	if _, scanErr := fmt.Sscanf(string(out), "%d.%d.%d", &v[0], &v[1], &v[2]); scanErr != nil || err != nil {
		e.Detail = strings.TrimSpace(string(out))
		if err != nil {
			e.Detail = strings.TrimSpace(e.Detail + "\n" + err.Error())
		}
		return e
	}
	if slices.Compare(v, minVersion) < 0 {
		e.What = fmt.Sprintf("Claude Code %d.%d.%d is too old; How and Huh need %s or later.", v[0], v[1], v[2], floor)
		return e
	}
	return nil
}

func codeError(detail string) *core.Error {
	return &core.Error{What: "couldn't get an answer from Claude Code.", Detail: detail,
		Next: "Check that `claude` works on its own, or set ANTHROPIC_API_KEY to use the Anthropic API instead."}
}

// env is ours, without CLAUDE_CODE_EFFORT_LEVEL, which would override
// --effort, and with Claude Code's own retries capped: exec keeps the last
// value of a key.
//
// shortcut: other inherited CLAUDE_CODE_* variables pass through, as Bedrock
// and Vertex config lives in them, even when How runs inside a Claude Code
// session; strip more of them if one turns out to change an answer.
func env() []string {
	e := slices.DeleteFunc(os.Environ(), func(kv string) bool { return strings.HasPrefix(kv, "CLAUDE_CODE_EFFORT_LEVEL=") })
	return append(e, "CLAUDE_CODE_MAX_RETRIES=2")
}
