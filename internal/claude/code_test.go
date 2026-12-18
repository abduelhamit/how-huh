package claude_test

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/abduelhamit/how-huh/internal/claude"
	"github.com/abduelhamit/how-huh/internal/core"
)

// stubScript is a fake claude: it answers --version from the file version,
// records each call's argv, env and stdin, and replies with the files reply,
// stderr and exit.
const stubScript = `#!/bin/sh
d=$(dirname "$0")
echo "$1" >> "$d/calls"
if [ "$1" = --version ]; then cat "$d/version"; exit 0; fi
printf '%s\0' "$@" > "$d/argv"
env > "$d/env"
cat > "$d/stdin"
cat "$d/stderr" >&2
cat "$d/reply"
exit "$(cat "$d/exit")"
`

type stub struct{ dir string }

// stubClaude puts a fake claude first on a PATH that has no real one, with a
// version above the floor and an empty successful reply.
func stubClaude(t *testing.T) stub {
	t.Helper()
	s := stub{t.TempDir()}
	s.write(t, "claude", stubScript)
	if err := os.Chmod(filepath.Join(s.dir, "claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	s.write(t, "version", "2.1.332 (Claude Code)\n")
	s.write(t, "reply", `{"type":"result","subtype":"success","is_error":false,"result":"Lists files."}`)
	s.write(t, "stderr", "")
	s.write(t, "exit", "0")
	t.Setenv("PATH", s.dir+":/usr/bin:/bin")
	return s
}

func (s stub) write(t *testing.T, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(s.dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func (s stub) read(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(s.dir, name))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return string(b)
}

func (s stub) argv(t *testing.T) []string {
	return strings.Split(strings.TrimSuffix(s.read(t, "argv"), "\x00"), "\x00")
}

func TestClaudeCodeRouteRunsTheHardenedInvocation(t *testing.T) {
	s := stubClaude(t)

	answer, err := claude.NewCode("", "").Ask(context.Background(), "SYSTEM\nline 2", "USER", nil)
	if err != nil {
		t.Fatal(err)
	}
	if answer != "Lists files." {
		t.Errorf("answer = %q", answer)
	}
	want := []string{"-p", "--safe-mode", "--setting-sources", "user", "--strict-mcp-config", "--tools", "",
		"--no-session-persistence", "--output-format", "json", "--model", "claude-haiku-5-5", "--effort", "high",
		"--system-prompt", "SYSTEM\nline 2", "USER"}
	if got := s.argv(t); !reflect.DeepEqual(got, want) {
		t.Errorf("argv = %q\nwant   %q", got, want)
	}
}

func TestClaudeCodeRoutePassesTheSchemaHOWHUH_MODELAndHOWHUH_EFFORT(t *testing.T) {
	s := stubClaude(t)
	noCredentials(t)
	t.Setenv("HOWHUH_MODEL", "claude-sonnet-5-5[1m]")
	t.Setenv("HOWHUH_EFFORT", "xhigh")
	s.write(t, "reply", `{"type":"result","subtype":"success","is_error":false,"result":"","structured_output":{"command":"ls -la"}}`)
	schema := map[string]any{"type": "object"}

	answer, err := claude.New().Ask(context.Background(), "S", "U", schema)
	if err != nil {
		t.Fatal(err)
	}
	if !jsonEqual(t, answer, `{"command":"ls -la"}`) {
		t.Errorf("answer = %q, want the structured output", answer)
	}
	want := []string{"-p", "--safe-mode", "--setting-sources", "user", "--strict-mcp-config", "--tools", "",
		"--no-session-persistence", "--output-format", "json", "--model", "claude-sonnet-5-5[1m]", "--effort", "xhigh",
		"--system-prompt", "S", "--json-schema", `{"type":"object"}`, "U"}
	if got := s.argv(t); !reflect.DeepEqual(got, want) {
		t.Errorf("argv = %q\nwant   %q", got, want)
	}
}

func TestMissingStructuredOutputIsNoCommand(t *testing.T) {
	for _, tt := range []struct{ name, reply string }{
		{"missing", `{"type":"result","subtype":"success","is_error":false,"result":"I can't help with that."}`},
		{"null", `{"type":"result","subtype":"success","is_error":false,"result":"I can't help with that.","structured_output":null}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := stubClaude(t)
			s.write(t, "reply", tt.reply)

			_, err := claude.NewCode("", "").Ask(context.Background(), "S", "U", map[string]any{"type": "object"})
			if r := as[*core.Refusal](t, err); r.Text != "I can't help with that." {
				t.Errorf("Text = %q, want result", r.Text)
			}
		})
	}
}

const ccNext = "Check that `claude` works on its own, or set ANTHROPIC_API_KEY to use the Anthropic API instead."

func TestIsErrorIsAFailureWhateverTheSubtype(t *testing.T) {
	tests := []struct{ name, reply, exit, detail string }{
		// Missing auth prints as a "success" result with is_error set.
		{"success subtype", `{"type":"result","subtype":"success","is_error":true,"result":"Not logged in · Please run /login"}`, "1",
			"Not logged in · Please run /login"},
		// The error arm carries its text in errors, not result.
		{"error arm", `{"type":"result","subtype":"error_during_execution","is_error":true,"errors":["first","second"]}`, "1",
			"first\nsecond"},
		{"exit 0", `{"type":"result","subtype":"success","is_error":true,"result":"API Error: 529 Overloaded","structured_output":{"command":"ls"}}`, "0",
			"API Error: 529 Overloaded"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := stubClaude(t)
			s.write(t, "reply", tt.reply)
			s.write(t, "exit", tt.exit)

			_, err := claude.NewCode("", "").Ask(context.Background(), "S", "U", map[string]any{"type": "object"})
			want := core.Error{What: "couldn't get an answer from Claude Code.", Detail: tt.detail, Next: ccNext}
			if e := as[*core.Error](t, err); *e != want {
				t.Errorf("err = %+v\nwant  %+v", *e, want)
			}
		})
	}
}

func TestOutputThatIsNotJSONShowsStderrAndTheExitCode(t *testing.T) {
	s := stubClaude(t)
	s.write(t, "reply", "")
	s.write(t, "stderr", "error: unknown option '--safe-mode'\n")
	s.write(t, "exit", "3")

	_, err := claude.NewCode("", "").Ask(context.Background(), "S", "U", nil)
	want := core.Error{What: "couldn't get an answer from Claude Code.",
		Detail: "error: unknown option '--safe-mode'\nexit code 3", Next: ccNext}
	if e := as[*core.Error](t, err); *e != want {
		t.Errorf("err = %+v\nwant  %+v", *e, want)
	}
}

// Claude Code answers despite an unknown --effort, warning on stderr only.
func TestStderrFailsAnOtherwiseSuccessfulRun(t *testing.T) {
	s := stubClaude(t)
	warning := "Warning: Unknown --effort value 'hihg' — ignoring it and using the default effort. Valid values: low, medium, high, xhigh, max."
	s.write(t, "stderr", warning+"\n")

	_, err := claude.NewCode("", "hihg").Ask(context.Background(), "S", "U", nil)
	want := core.Error{What: "couldn't get an answer from Claude Code.", Detail: warning, Next: ccNext}
	if e := as[*core.Error](t, err); *e != want {
		t.Errorf("err = %+v\nwant  %+v", *e, want)
	}
}

func TestClaudeCodeRouteForcesRetriesDropsEffortAndKeepsStdinOut(t *testing.T) {
	s := stubClaude(t)
	t.Setenv("CLAUDE_CODE_MAX_RETRIES", "9")
	t.Setenv("CLAUDE_CODE_EFFORT_LEVEL", "high")
	t.Setenv("CLAUDE_CODE_USE_BEDROCK", "1") // provider config stays
	// A stdin with data waiting, as when How reads a piped task.
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	w.WriteString("LEAKED STDIN")
	w.Close()
	stdin := os.Stdin
	os.Stdin = r
	t.Cleanup(func() { os.Stdin = stdin; r.Close() })

	if _, err := claude.NewCode("", "").Ask(context.Background(), "S", "U", nil); err != nil {
		t.Fatal(err)
	}
	env := "\n" + s.read(t, "env")
	for _, want := range []string{"\nCLAUDE_CODE_MAX_RETRIES=2\n", "\nCLAUDE_CODE_USE_BEDROCK=1\n"} {
		if strings.Count(env, want) != 1 {
			t.Errorf("env has %q %d times, want once", want, strings.Count(env, want))
		}
	}
	if strings.Contains(env, "\nCLAUDE_CODE_EFFORT_LEVEL=") || strings.Contains(env, "\nCLAUDE_CODE_MAX_RETRIES=9") {
		t.Error("env has CLAUDE_CODE_EFFORT_LEVEL or the inherited CLAUDE_CODE_MAX_RETRIES")
	}
	if got := s.read(t, "stdin"); got != "" {
		t.Errorf("claude read stdin %q, want nothing", got)
	}
}

func TestClaudeCodeBelowTheFloorFailsBeforeAsking(t *testing.T) {
	tests := []struct{ name, version, what, detail string }{
		{"too old", "2.1.313 (Claude Code)\n", "Claude Code 2.1.313 is too old; How and Huh need 2.1.314 or later.", ""},
		{"older minor", "2.0.999 (Claude Code)\n", "Claude Code 2.0.999 is too old; How and Huh need 2.1.314 or later.", ""},
		{"unparsable", "Claude Code nightly\n", "Claude Code is too old; How and Huh need 2.1.314 or later.", "Claude Code nightly"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := stubClaude(t)
			s.write(t, "version", tt.version)

			_, err := claude.NewCode("", "").Ask(context.Background(), "S", "U", nil)
			want := core.Error{What: tt.what, Detail: tt.detail, Next: "Run `claude update`, or set ANTHROPIC_API_KEY."}
			if e := as[*core.Error](t, err); *e != want {
				t.Errorf("err = %+v\nwant  %+v", *e, want)
			}
			if got := s.read(t, "calls"); got != "--version\n" {
				t.Errorf("claude calls = %q, want only --version", got)
			}
		})
	}
}

func TestClaudeCodeVersionIsCheckedBeforeEachCall(t *testing.T) {
	for _, version := range []string{"2.1.314 (Claude Code)\n", "2.2.0 (Claude Code)\n", "10.0.0 (Claude Code)\n"} {
		t.Run(version, func(t *testing.T) {
			s := stubClaude(t)
			s.write(t, "version", version)
			c := claude.NewCode("", "")

			for range 2 {
				if _, err := c.Ask(context.Background(), "S", "U", nil); err != nil {
					t.Fatal(err)
				}
			}
			if got := s.read(t, "calls"); got != "--version\n-p\n--version\n-p\n" {
				t.Errorf("claude calls = %q, want --version before each -p", got)
			}
		})
	}
}

func TestAnUnencodableSchemaIsAClaudeCodeRouteError(t *testing.T) {
	stubClaude(t)
	_, err := claude.NewCode("", "").Ask(context.Background(), "S", "U", map[string]any{"type": make(chan int)})
	if e := as[*core.Error](t, err); e.What != "couldn't get an answer from Claude Code." {
		t.Errorf("err = %#v, want the Claude Code Route's *core.Error", err)
	}
}
