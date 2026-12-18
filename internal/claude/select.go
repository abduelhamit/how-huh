package claude

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/abduelhamit/how-huh/internal/core"
)

// New is the Claude Backend on the Route the user has: the API Route when
// the SDK's credential chain yields a credential, else the Claude Code Route
// when claude is on PATH. Only a missing credential falls through, which
// includes an unnamed default profile without usable credentials, as after
// `ant auth logout`; any other API Route failure surfaces from Ask. Either Route takes HOWHUH_MODEL
// and HOWHUH_EFFORT.
func New() core.Backend {
	model, effort := os.Getenv("HOWHUH_MODEL"), os.Getenv("HOWHUH_EFFORT")
	api := NewAPI(model, effort)
	if !api.noCredential() {
		return api
	}
	if _, err := exec.LookPath("claude"); err == nil {
		return NewCode(model, effort)
	}
	return noRoute{}
}

// noCredential tries a request that never leaves the process. The SDK only
// raises its no-credentials error at request time, and retries it for about
// 1.4 s, so a real request would delay every Claude Code Route answer.
// The SDK skips that check once a client has more than one middleware, so
// adding any option.WithMiddleware breaks Route selection.
func (a *API) noCredential() bool {
	_, err := a.client.Messages.New(context.Background(), anthropic.MessageNewParams{},
		option.WithHTTPClient(offline{}), option.WithMaxRetries(0))
	// shortcut: matches the SDK's error text, as NoCredentialsError and
	// CredentialResolutionError are internal (anthropic-sdk-go internal/auth);
	// use errors.As once upstream exports them.
	if err == nil {
		return false
	}
	msg := err.Error()
	// A profile named in ANTHROPIC_PROFILE is a deliberate choice, so its
	// failure surfaces, as the SDK's own chain does.
	return strings.Contains(msg, "no Anthropic credentials found") ||
		strings.Contains(msg, "credential resolution error") && os.Getenv("ANTHROPIC_PROFILE") == ""
}

// offline is an HTTP client that sends nothing: reaching it means the SDK
// found a credential.
type offline struct{}

func (offline) Do(*http.Request) (*http.Response, error) { return nil, errors.New("offline") }

type noRoute struct{}

func (noRoute) Ask(context.Context, string, string, map[string]any) (string, error) {
	return "", &core.Error{What: "found no way to reach Claude.", Next: `Do one of these:
  - set ANTHROPIC_API_KEY to a key from console.anthropic.com
  - run ` + "`ant auth login`" + `
  - install Claude Code ` + floor + ` or later and log in
See https://github.com/abduelhamit/how-huh#setup`}
}
