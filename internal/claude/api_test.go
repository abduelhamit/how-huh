package claude_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/abduelhamit/how-huh/internal/claude"
	"github.com/abduelhamit/how-huh/internal/core"
)

// stubAPI serves /v1/messages with status and body, and returns the decoded
// request bodies it got.
func stubAPI(t *testing.T, status int, body string) *[]map[string]any {
	t.Helper()
	var reqs []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/messages" {
			t.Errorf("path %s", r.URL.Path)
		}
		raw, _ := io.ReadAll(r.Body)
		var req map[string]any
		if err := json.Unmarshal(raw, &req); err != nil {
			t.Errorf("request body %s: %v", raw, err)
		}
		reqs = append(reqs, req)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)

	// Only a dummy key and the stub: keep a developer's own credentials out.
	for _, k := range []string{"ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_PROFILE", "ANTHROPIC_FEDERATION_RULE_ID",
		"ANTHROPIC_ORGANIZATION_ID", "ANTHROPIC_IDENTITY_TOKEN_FILE", "ANTHROPIC_IDENTITY_TOKEN", "HOWHUH_MODEL"} {
		t.Setenv(k, "")
	}
	t.Setenv("ANTHROPIC_CONFIG_DIR", t.TempDir())
	t.Setenv("ANTHROPIC_API_KEY", "dummy")
	t.Setenv("ANTHROPIC_BASE_URL", srv.URL)
	return &reqs
}

const okReply = `{"id":"msg_1","type":"message","role":"assistant","model":"claude-haiku-5-5",
"content":[{"type":"text","text":"Lists "},{"type":"text","text":"files."}],
"stop_reason":"end_turn","stop_sequence":null,"stop_details":null,"usage":{"input_tokens":1,"output_tokens":1}}`

func TestAPIRouteSendsHaikuAtLowEffort(t *testing.T) {
	reqs := stubAPI(t, 200, okReply)
	t.Setenv("ANTHROPIC_MODEL", "claude-opus-5-5") // not a fallback

	answer, err := claude.NewAPI().Ask(context.Background(), "SYSTEM", "USER", nil)
	if err != nil {
		t.Fatal(err)
	}
	if answer != "Lists files." {
		t.Errorf("answer = %q", answer)
	}
	if len(*reqs) != 1 {
		t.Fatalf("%d requests, want 1", len(*reqs))
	}
	req := (*reqs)[0]
	if req["model"] != "claude-haiku-5-5" {
		t.Errorf("model = %v", req["model"])
	}
	out, _ := req["output_config"].(map[string]any)
	if out["effort"] != "low" {
		t.Errorf("output_config = %v, want effort low", req["output_config"])
	}
	if _, ok := out["format"]; ok {
		t.Errorf("output_config.format sent for a nil schema: %v", out["format"])
	}
	if _, ok := req["thinking"]; ok {
		t.Errorf("thinking = %v, want it omitted", req["thinking"])
	}
	if got, _ := json.Marshal(req["system"]); string(got) != `[{"text":"SYSTEM","type":"text"}]` {
		t.Errorf("system = %s", got)
	}
	if got, _ := json.Marshal(req["messages"]); string(got) != `[{"content":[{"text":"USER","type":"text"}],"role":"user"}]` {
		t.Errorf("messages = %s", got)
	}
}

func TestHOWHUH_MODELOverridesTheModelVerbatim(t *testing.T) {
	reqs := stubAPI(t, 200, okReply)
	t.Setenv("HOWHUH_MODEL", "my-gateway/Claude Sonnet")

	if _, err := claude.NewAPI().Ask(context.Background(), "S", "U", nil); err != nil {
		t.Fatal(err)
	}
	if got := (*reqs)[0]["model"]; got != "my-gateway/Claude Sonnet" {
		t.Errorf("model = %v", got)
	}
}

func TestAPIRouteErrorNamesTheAnthropicAPI(t *testing.T) {
	stubAPI(t, 401, `{"type":"error","error":{"type":"authentication_error","message":"invalid x-api-key"},"request_id":"req_1"}`)

	_, err := claude.NewAPI().Ask(context.Background(), "S", "U", nil)
	var e *core.Error
	if !errors.As(err, &e) {
		t.Fatalf("err = %v (%T), want *core.Error", err, err)
	}
	if e.What != "couldn't get an answer from the Anthropic API." {
		t.Errorf("What = %q", e.What)
	}
	if !strings.Contains(e.Detail, "invalid x-api-key") {
		t.Errorf("Detail = %q, want the SDK message", e.Detail)
	}
}

func TestAPIRouteReportsRefusalAndCutoffWithTheModelsText(t *testing.T) {
	tests := []struct {
		name, reply, wantText string
		wantErr               error
	}{
		{"refusal", `{"id":"msg_1","type":"message","role":"assistant","model":"claude-haiku-5-5","content":[],
"stop_reason":"refusal","stop_sequence":null,"stop_details":{"type":"refusal","category":"cyber","explanation":"I can't help with that."},
"usage":{"input_tokens":1,"output_tokens":1}}`, "I can't help with that.", core.ErrRefused},
		{"max_tokens", `{"id":"msg_1","type":"message","role":"assistant","model":"claude-haiku-5-5",
"content":[{"type":"text","text":"Lists files in"}],
"stop_reason":"max_tokens","stop_sequence":null,"stop_details":null,"usage":{"input_tokens":1,"output_tokens":2048}}`, "Lists files in", core.ErrCutOff},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stubAPI(t, 200, tt.reply)
			text, err := claude.NewAPI().Ask(context.Background(), "S", "U", nil)
			if !errors.Is(err, tt.wantErr) || text != tt.wantText {
				t.Errorf("Ask = %q, %v; want %q, %v", text, err, tt.wantText, tt.wantErr)
			}
		})
	}
}
