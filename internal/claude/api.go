// Package claude is the Claude Backend and its Routes.
package claude

import (
	"cmp"
	"context"
	"errors"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"

	"github.com/abduelhamit/how-huh/internal/core"
)

// API is the API Route: the SDK's default credential chain, never a
// credential of our own.
type API struct {
	client anthropic.Client
	model  string // HOWHUH_MODEL, named in the model-not-found hint; empty means Haiku
	effort anthropic.OutputConfigEffort
}

// NewAPI builds the API Route with model and effort verbatim, or
// defaultModel and defaultEffort when they're empty.
func NewAPI(model, effort string) *API {
	return &API{client: anthropic.NewClient(), model: model, effort: cmp.Or(anthropic.OutputConfigEffort(effort), defaultEffort)}
}

func (a *API) Ask(ctx context.Context, system, user string, schema map[string]any) (string, error) {
	model := cmp.Or(a.model, defaultModel)
	params := anthropic.MessageNewParams{
		Model: model,
		// Huh's explanations and How's commands take a few hundred tokens; the
		// rest is room for adaptive thinking, which reached 1.8k at high effort
		// and grows with HOWHUH_EFFORT's xhigh and max.
		MaxTokens: 16384,
		System:    []anthropic.TextBlockParam{{Text: system}},
		Messages:  []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(user))},
		// No Thinking: {"type":"disabled"} 400s on non-Haiku models HOWHUH_MODEL may pick.
		OutputConfig: anthropic.OutputConfigParam{
			Effort: a.effort,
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

const (
	// defaultModel is either Route's model when HOWHUH_MODEL is unset.
	defaultModel = anthropic.ModelClaudeHaiku5_5
	// defaultEffort is either Route's effort when HOWHUH_EFFORT is unset:
	// Haiku at low guessed wrong facts in the eval.
	defaultEffort = anthropic.OutputConfigEffortHigh
)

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
		if a.model != "" {
			e.Next = "HOWHUH_MODEL is `" + a.model + "`; unset it or pick a model your credential can use."
		}
	}
	return e
}
