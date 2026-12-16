package claude_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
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

const commandSchema = `{"type":"object","properties":{"command":{"type":"string"}},"required":["command"],"additionalProperties":false}`

func TestAPIRouteSendsTheSchemaAsTheOutputFormat(t *testing.T) {
	reqs := stubAPI(t, 200, `{"id":"msg_1","type":"message","role":"assistant","model":"claude-haiku-5-5",
"content":[{"type":"text","text":"{\"command\":\"ls\"}"}],
"stop_reason":"end_turn","stop_sequence":null,"stop_details":null,"usage":{"input_tokens":1,"output_tokens":1}}`)
	var schema map[string]any
	json.Unmarshal([]byte(commandSchema), &schema)

	answer, err := claude.NewAPI().Ask(context.Background(), "S", "U", schema)
	if err != nil {
		t.Fatal(err)
	}
	if answer != `{"command":"ls"}` {
		t.Errorf("answer = %q", answer)
	}
	got, _ := json.Marshal((*reqs)[0]["output_config"])
	if want := `{"effort":"low","format":{"schema":` + commandSchema + `,"type":"json_schema"}}`; !jsonEqual(t, string(got), want) {
		t.Errorf("output_config = %s\nwant %s", got, want)
	}
}

func jsonEqual(t *testing.T, a, b string) bool {
	t.Helper()
	var x, y any
	if err := json.Unmarshal([]byte(a), &x); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(b), &y); err != nil {
		t.Fatal(err)
	}
	return reflect.DeepEqual(x, y)
}

func TestRefusalIsACoreRefusal(t *testing.T) {
	tests := []struct{ name, stopDetails, want string }{
		{"with explanation", `{"type":"refusal","category":"cyber","explanation":"I can't help with that."}`, "I can't help with that."},
		{"without explanation", `null`, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stubAPI(t, 200, `{"id":"msg_1","type":"message","role":"assistant","model":"claude-haiku-5-5",
"content":[],"stop_reason":"refusal","stop_sequence":null,"stop_details":`+tt.stopDetails+`,"usage":{"input_tokens":1,"output_tokens":1}}`)

			_, err := claude.NewAPI().Ask(context.Background(), "S", "U", nil)
			var r *core.Refusal
			if !errors.As(err, &r) {
				t.Fatalf("err = %v (%T), want *core.Refusal", err, err)
			}
			if r.Text != tt.want {
				t.Errorf("Text = %q, want %q", r.Text, tt.want)
			}
		})
	}
}

func TestMaxTokensReturnsThePartialAnswerAndErrCutOff(t *testing.T) {
	stubAPI(t, 200, `{"id":"msg_1","type":"message","role":"assistant","model":"claude-haiku-5-5",
"content":[{"type":"text","text":"Lists fi"}],
"stop_reason":"max_tokens","stop_sequence":null,"stop_details":null,"usage":{"input_tokens":1,"output_tokens":1}}`)

	answer, err := claude.NewAPI().Ask(context.Background(), "S", "U", nil)
	if !errors.Is(err, core.ErrCutOff) {
		t.Errorf("err = %v, want core.ErrCutOff", err)
	}
	if answer != "Lists fi" {
		t.Errorf("answer = %q, want the partial answer", answer)
	}
}
