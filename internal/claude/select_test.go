package claude_test

import (
	"context"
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
			profile(t, `{"authentication":{"type":"user_oauth"}}`, `{"type":"oauth_token","access_token":"dummy"}`)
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

// profile writes the default profile that `ant auth login` leaves, with no
// credentials file when credentials is empty.
func profile(t *testing.T, config, credentials string) {
	t.Helper()
	dir := os.Getenv("ANTHROPIC_CONFIG_DIR")
	for name, content := range map[string]string{"configs/default.json": config, "credentials/default.json": credentials} {
		if content == "" {
			continue
		}
		os.MkdirAll(filepath.Join(dir, filepath.Dir(name)), 0o700)
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestWithoutACredentialClaudeCodeAnswersAtOnce(t *testing.T) {
	const oauth = `{"authentication":{"type":"user_oauth","client_id":"c"}}`
	tests := []struct {
		name  string
		setup func(t *testing.T)
	}{
		{"nothing set", func(t *testing.T) {}},
		{"after ant auth logout", func(t *testing.T) { profile(t, oauth, "") }},
		{"no refresh token", func(t *testing.T) { profile(t, oauth, `{"type":"oauth_token","access_token":"dummy"}`) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			noCredentials(t)
			tt.setup(t)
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
		})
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
		{"named profile logged out", func(t *testing.T) {
			noCredentials(t)
			profile(t, `{"authentication":{"type":"user_oauth","client_id":"c"}}`, "")
			t.Setenv("ANTHROPIC_PROFILE", "default")
		}, "credential resolution error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setup(t)
			s := stubClaude(t)

			_, err := claude.New().Ask(context.Background(), "S", "U", nil)
			e := as[*core.Error](t, err)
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
	want := core.Error{What: "found no way to reach Claude.", Next: `Do one of these:
  - set ANTHROPIC_API_KEY to a key from console.anthropic.com
  - run ` + "`ant auth login`" + `
  - install Claude Code 2.1.314 or later and log in
See https://github.com/abduelhamit/how-huh#setup`}
	if e := as[*core.Error](t, err); *e != want {
		t.Errorf("err = %+v\nwant  %+v", *e, want)
	}
}
