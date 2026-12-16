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
// when claude is on PATH. Only a missing credential falls through; any other
// API Route failure surfaces from Ask. Either Route takes HOWHUH_MODEL.
func New() core.Backend {
	model := os.Getenv("HOWHUH_MODEL")
	api := NewAPI(model)
	if !api.noCredential() {
		return api
	}
	if _, err := exec.LookPath("claude"); err == nil {
		return NewCode(model)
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
	// shortcut: matches the SDK's error text, as NoCredentialsError is internal
	// (anthropic-sdk-go internal/auth); use errors.As once upstream exports it.
	return err != nil && strings.Contains(err.Error(), "no Anthropic credentials found")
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
