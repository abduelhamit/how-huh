package claude_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/abduelhamit/how-huh/internal/claude"
	"github.com/abduelhamit/how-huh/internal/core"
)

type reply struct {
	status int
	body   string
}

// stubAPI serves /v1/messages with the replies in turn, repeating the last,
// and returns the decoded request bodies it got.
func stubAPI(t *testing.T, replies ...reply) *[]map[string]any {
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
		rep := replies[min(len(reqs), len(replies))-1]
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(rep.status)
		io.WriteString(w, rep.body)
	}))
	t.Cleanup(srv.Close)

	// Only a dummy key and the stub.
	noCredentials(t)
	t.Setenv("ANTHROPIC_API_KEY", "dummy")
	t.Setenv("ANTHROPIC_BASE_URL", srv.URL)
	return &reqs
}

// noCredentials keeps a developer's own credentials away from the SDK.
func noCredentials(t *testing.T) {
	t.Helper()
	for _, k := range []string{"ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_BASE_URL", "ANTHROPIC_PROFILE",
		"ANTHROPIC_FEDERATION_RULE_ID", "ANTHROPIC_ORGANIZATION_ID", "ANTHROPIC_IDENTITY_TOKEN_FILE",
		"ANTHROPIC_IDENTITY_TOKEN", "HOWHUH_MODEL"} {
		t.Setenv(k, "") // restores it after the test
		os.Unsetenv(k)  // the SDK takes a set but empty ANTHROPIC_PROFILE as a profile name
	}
	t.Setenv("ANTHROPIC_CONFIG_DIR", t.TempDir())
}

const okReply = `{"id":"msg_1","type":"message","role":"assistant","model":"claude-haiku-5-5",
"content":[{"type":"text","text":"Lists "},{"type":"text","text":"files."}],
"stop_reason":"end_turn","stop_sequence":null,"stop_details":null,"usage":{"input_tokens":1,"output_tokens":1}}`

func TestAPIRouteSendsHaikuAtLowEffort(t *testing.T) {
	reqs := stubAPI(t, reply{200, okReply})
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
	reqs := stubAPI(t, reply{200, okReply})
	t.Setenv("HOWHUH_MODEL", "my-gateway/Claude Sonnet")

	if _, err := claude.NewAPI().Ask(context.Background(), "S", "U", nil); err != nil {
		t.Fatal(err)
	}
	if got := (*reqs)[0]["model"]; got != "my-gateway/Claude Sonnet" {
		t.Errorf("model = %v", got)
	}
}

func TestOtherAPIErrorsShowTheMessageWithNoNextStep(t *testing.T) {
	tests := []struct {
		name, body, detail string
		exact              bool
	}{
		{"bad key", `{"type":"error","error":{"type":"authentication_error","message":"invalid x-api-key"},"request_id":"req_1"}`,
			"invalid x-api-key", true},
		// A gateway's non-JSON reply has no message; the SDK's own text keeps the cause.
		{"gateway page", `<html>Unauthorized</html>`, "<html>Unauthorized</html>", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stubAPI(t, reply{401, tt.body})
			t.Setenv("HOWHUH_MODEL", "nope")

			_, err := claude.NewAPI().Ask(context.Background(), "S", "U", nil)
			var e *core.Error
			if !errors.As(err, &e) {
				t.Fatalf("err = %v (%T), want *core.Error", err, err)
			}
			if e.What != "couldn't get an answer from the Anthropic API." {
				t.Errorf("What = %q", e.What)
			}
			if tt.exact && e.Detail != tt.detail || !strings.Contains(e.Detail, tt.detail) {
				t.Errorf("Detail = %q, want %q", e.Detail, tt.detail)
			}
			if e.Next != "" {
				t.Errorf("Next = %q, want none", e.Next)
			}
		})
	}
}

const notFound = `{"type":"error","error":{"type":"not_found_error","message":"model: nope"},"request_id":"req_1"}`

func TestModelNotFoundSuggestsHOWHUH_MODEL(t *testing.T) {
	tests := []struct {
		name, model, next string
	}{
		{"unset", "", "Set HOWHUH_MODEL to a model your account or gateway allows."},
		{"set", "nope", "HOWHUH_MODEL is `nope`; unset it or pick a model your credential can use."},
		// Set to the default still names the setting the user chose.
		{"set to Haiku", "claude-haiku-5-5", "HOWHUH_MODEL is `claude-haiku-5-5`; unset it or pick a model your credential can use."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stubAPI(t, reply{404, notFound})
			t.Setenv("HOWHUH_MODEL", tt.model)

			_, err := claude.NewAPI().Ask(context.Background(), "S", "U", nil)
			var e *core.Error
			if !errors.As(err, &e) {
				t.Fatalf("err = %v (%T), want *core.Error", err, err)
			}
			want := core.Error{What: "couldn't get an answer from the Anthropic API.", Detail: "model: nope", Next: tt.next}
			if *e != want {
				t.Errorf("err = %+v\nwant  %+v", *e, want)
			}
		})
	}
}

const effortUnsupported = `{"type":"error","error":{"type":"invalid_request_error","message":"This model does not support the effort parameter."},"request_id":"req_1"}`

func TestEffortUnsupportedIsRetriedOnceWithoutEffort(t *testing.T) {
	reqs := stubAPI(t, reply{400, effortUnsupported}, reply{200, okReply})
	t.Setenv("HOWHUH_MODEL", "claude-3-5-haiku")
	schema := map[string]any{"type": "object"}

	answer, err := claude.NewAPI().Ask(context.Background(), "S", "U", schema)
	if err != nil {
		t.Fatal(err)
	}
	if answer != "Lists files." {
		t.Errorf("answer = %q", answer)
	}
	if len(*reqs) != 2 {
		t.Fatalf("%d requests, want 2", len(*reqs))
	}
	if out, _ := (*reqs)[0]["output_config"].(map[string]any); out["effort"] != "low" {
		t.Errorf("first output_config = %v, want effort low", out)
	}
	out, _ := (*reqs)[1]["output_config"].(map[string]any)
	if _, ok := out["effort"]; ok {
		t.Errorf("retry output_config = %v, want no effort", out)
	}
	if out["format"] == nil {
		t.Errorf("retry output_config = %v, want the format kept", out)
	}
}

func TestEffortRetryFailingShowsTheRetrysError(t *testing.T) {
	reqs := stubAPI(t, reply{400, effortUnsupported}, reply{404, notFound})

	_, err := claude.NewAPI().Ask(context.Background(), "S", "U", nil)
	var e *core.Error
	if !errors.As(err, &e) || e.Detail != "model: nope" {
		t.Errorf("err = %v, want the retry's 404", err)
	}
	if len(*reqs) != 2 {
		t.Errorf("%d requests, want 2", len(*reqs))
	}
}

func TestOtherBadRequestsAreNotRetried(t *testing.T) {
	reqs := stubAPI(t, reply{400, `{"type":"error","error":{"type":"invalid_request_error","message":"output_config: Extra inputs are not permitted"},"request_id":"req_1"}`})

	if _, err := claude.NewAPI().Ask(context.Background(), "S", "U", nil); err == nil {
		t.Fatal("no error")
	}
	if len(*reqs) != 1 {
		t.Errorf("%d requests, want 1", len(*reqs))
	}
}

const commandSchema = `{"type":"object","properties":{"command":{"type":"string"}},"required":["command"],"additionalProperties":false}`

func TestAPIRouteSendsTheSchemaAsTheOutputFormat(t *testing.T) {
	reqs := stubAPI(t, reply{200, `{"id":"msg_1","type":"message","role":"assistant","model":"claude-haiku-5-5",
"content":[{"type":"text","text":"{\"command\":\"ls\"}"}],
"stop_reason":"end_turn","stop_sequence":null,"stop_details":null,"usage":{"input_tokens":1,"output_tokens":1}}`})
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
			stubAPI(t, reply{200, `{"id":"msg_1","type":"message","role":"assistant","model":"claude-haiku-5-5",
"content":[],"stop_reason":"refusal","stop_sequence":null,"stop_details":` + tt.stopDetails + `,"usage":{"input_tokens":1,"output_tokens":1}}`})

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
	stubAPI(t, reply{200, `{"id":"msg_1","type":"message","role":"assistant","model":"claude-haiku-5-5",
"content":[{"type":"text","text":"Lists fi"}],
"stop_reason":"max_tokens","stop_sequence":null,"stop_details":null,"usage":{"input_tokens":1,"output_tokens":1}}`})

	answer, err := claude.NewAPI().Ask(context.Background(), "S", "U", nil)
	if !errors.Is(err, core.ErrCutOff) {
		t.Errorf("err = %v, want core.ErrCutOff", err)
	}
	if answer != "Lists fi" {
		t.Errorf("answer = %q, want the partial answer", answer)
	}
}
