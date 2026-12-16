// Package claude is the Claude Backend and its Routes.
package claude

import (
	"cmp"
	"context"
	"os"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"

	"github.com/abduelhamit/how-huh/internal/core"
)

// API is the API Route: the SDK's default credential chain, never a
// credential of our own.
type API struct {
	client anthropic.Client
	model  anthropic.Model
}

// NewAPI builds the API Route with Haiku, or HOWHUH_MODEL verbatim.
func NewAPI() *API {
	model := anthropic.ModelClaudeHaiku5_5
	if m := os.Getenv("HOWHUH_MODEL"); m != "" {
		model = anthropic.Model(m)
	}
	return &API{client: anthropic.NewClient(), model: model}
}

func (a *API) Ask(ctx context.Context, system, user string, schema map[string]any) (string, error) {
	msg, err := a.client.Messages.New(ctx, anthropic.MessageNewParams{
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
	})
	if err != nil {
		return "", &core.Error{What: "couldn't get an answer from the Anthropic API.", Detail: err.Error()}
	}
	var text strings.Builder
	for _, b := range msg.Content {
		if b.Type == "text" {
			text.WriteString(b.Text)
		}
	}
	switch msg.StopReason {
	case anthropic.StopReasonRefusal:
		return cmp.Or(msg.StopDetails.Explanation, text.String()), core.ErrRefused
	case anthropic.StopReasonMaxTokens:
		return text.String(), core.ErrCutOff
	}
	return text.String(), nil
}
