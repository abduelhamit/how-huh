package claude_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/abduelhamit/how-huh/internal/claude"
	"github.com/abduelhamit/how-huh/internal/core"
)

const fromClaudeCode = `{"type":"result","subtype":"success","is_error":false,"result":"From Claude Code."}`

func TestAnAPICredentialWinsOverClaudeCode(t *testing.T) {
	tests := []struct {
		name  string
		setup func(t *testing.T)
	}{
		{"API key", func(t *testing.T) {}},
		{"ant auth login", func(t *testing.T) {
			t.Setenv("ANTHROPIC_API_KEY", "")
			dir := os.Getenv("ANTHROPIC_CONFIG_DIR")
			for name, content := range map[string]string{
				"configs/default.json":     `{"authentication":{"type":"user_oauth"}}`,
				"credentials/default.json": `{"type":"oauth_token","access_token":"dummy"}`,
			} {
				os.MkdirAll(filepath.Join(dir, filepath.Dir(name)), 0o700)
				if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reqs := stubAPI(t, reply{200, okReply})
			tt.setup(t)
			s := stubClaude(t)
			s.write(t, "reply", fromClaudeCode)

			answer, err := claude.New().Ask(context.Background(), "S", "U", nil)
			if err != nil {
				t.Fatal(err)
			}
			if answer != "Lists files." || len(*reqs) != 1 {
				t.Errorf("answer = %q after %d API requests, want the API's", answer, len(*reqs))
			}
			if got := s.read(t, "calls"); got != "" {
				t.Errorf("claude calls = %q, want none", got)
			}
		})
	}
}

func TestWithoutACredentialClaudeCodeAnswersAtOnce(t *testing.T) {
	noCredentials(t)
	s := stubClaude(t)
	s.write(t, "reply", fromClaudeCode)

	start := time.Now()
	b := claude.New()
	// The SDK retries its own no-credentials error for about 1.4 s.
	if d := time.Since(start); d > 500*time.Millisecond {
		t.Errorf("choosing the Route took %v", d)
	}
	answer, err := b.Ask(context.Background(), "S", "U", nil)
	if err != nil {
		t.Fatal(err)
	}
	if answer != "From Claude Code." {
		t.Errorf("answer = %q, want Claude Code's", answer)
	}
}

func TestOtherAPIFailuresDoNotFallThroughToClaudeCode(t *testing.T) {
	tests := []struct {
		name   string
		setup  func(t *testing.T)
		detail string
	}{
		{"bad key", func(t *testing.T) {
			stubAPI(t, reply{401, `{"type":"error","error":{"type":"authentication_error","message":"invalid x-api-key"},"request_id":"req_1"}`})
		}, "invalid x-api-key"},
		{"missing profile", func(t *testing.T) {
			noCredentials(t)
			t.Setenv("ANTHROPIC_PROFILE", "nope")
		}, `ANTHROPIC_PROFILE="nope"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setup(t)
			s := stubClaude(t)

			_, err := claude.New().Ask(context.Background(), "S", "U", nil)
			var e *core.Error
			if !errors.As(err, &e) {
				t.Fatalf("err = %v (%T), want *core.Error", err, err)
			}
			if e.What != "couldn't get an answer from the Anthropic API." || !strings.Contains(e.Detail, tt.detail) {
				t.Errorf("err = %+v, want the API Route's error with %q", *e, tt.detail)
			}
			if got := s.read(t, "calls"); got != "" {
				t.Errorf("claude calls = %q, want none", got)
			}
		})
	}
}

func TestWithNeitherRouteTheErrorListsTheSetups(t *testing.T) {
	noCredentials(t)
	t.Setenv("PATH", t.TempDir())

	_, err := claude.New().Ask(context.Background(), "S", "U", nil)
	var e *core.Error
	if !errors.As(err, &e) {
		t.Fatalf("err = %v (%T), want *core.Error", err, err)
	}
	want := core.Error{What: "found no way to reach Claude.", Next: `Do one of these:
  - set ANTHROPIC_API_KEY to a key from console.anthropic.com
  - run ` + "`ant auth login`" + `
  - install Claude Code 2.1.314 or later and log in
See https://github.com/abduelhamit/how-huh#setup`}
	if *e != want {
		t.Errorf("err = %+v\nwant  %+v", *e, want)
	}
}
