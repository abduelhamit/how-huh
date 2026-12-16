// Package claude is the Claude Backend and its Routes.
package claude

import (
	"context"
	"errors"
	"os"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"

	"github.com/abduelhamit/how-huh/internal/core"
)

// API is the API Route: the SDK's default credential chain, never a
// credential of our own.
type API struct {
	client   anthropic.Client
	model    anthropic.Model
	override string // HOWHUH_MODEL, named in the model-not-found hint
}

// NewAPI builds the API Route with Haiku, or HOWHUH_MODEL verbatim.
func NewAPI() *API {
	a := &API{client: anthropic.NewClient(), model: anthropic.ModelClaudeHaiku5_5, override: os.Getenv("HOWHUH_MODEL")}
	if a.override != "" {
		a.model = anthropic.Model(a.override)
	}
	return a
}

func (a *API) Ask(ctx context.Context, system, user string, schema map[string]any) (string, error) {
	params := anthropic.MessageNewParams{
		Model: a.model,
		// Huh's explanations and How's commands take a few hundred tokens; the
		// rest leaves room for the adaptive thinking that low effort may still do.
		MaxTokens: 2048,
		System:    []anthropic.TextBlockParam{{Text: system}},
		Messages:  []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(user))},
		// No Thinking: {"type":"disabled"} 400s on non-Haiku models HOWHUH_MODEL may pick; effort low keeps it short.
		OutputConfig: anthropic.OutputConfigParam{
			Effort: anthropic.OutputConfigEffortLow,
			Format: anthropic.JSONOutputFormatParam{Schema: schema}, // dropped when schema is nil
		},
	}
	msg, err := a.client.Messages.New(ctx, params)
	// shortcut: matches the API's error text, as no error code marks it; switch
	// to a code if the API adds one. An overridden older model rejects effort.
	var ae *anthropic.Error
	if errors.As(err, &ae) && ae.StatusCode == 400 && strings.Contains(ae.Message, "does not support the effort parameter") {
		params.OutputConfig.Effort = ""
		msg, err = a.client.Messages.New(ctx, params)
	}
	if err != nil {
		return "", a.error(err)
	}
	if msg.StopReason == anthropic.StopReasonRefusal {
		return "", &core.Refusal{Text: msg.StopDetails.Explanation}
	}
	var text strings.Builder
	for _, b := range msg.Content {
		if b.Type == "text" {
			text.WriteString(b.Text)
		}
	}
	if msg.StopReason == anthropic.StopReasonMaxTokens {
		return text.String(), core.ErrCutOff
	}
	return text.String(), nil
}

// error maps an SDK error to what the user sees: the API's own message, and
// for an unknown model a pointer to HOWHUH_MODEL.
func (a *API) error(err error) *core.Error {
	e := &core.Error{What: "couldn't get an answer from the Anthropic API.", Detail: err.Error()}
	var ae *anthropic.Error
	if !errors.As(err, &ae) {
		return e // network and other non-HTTP errors
	}
	if ae.Message != "" { // a gateway's non-JSON reply has none
		e.Detail = ae.Message
	}
	if ae.StatusCode == 404 && ae.Type() == anthropic.ErrorTypeNotFoundError {
		e.Next = "Set HOWHUH_MODEL to a model your account or gateway allows."
		if a.override != "" {
			e.Next = "HOWHUH_MODEL is `" + a.override + "`; unset it or pick a model your credential can use."
		}
	}
	return e
}
