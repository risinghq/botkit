package ai

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

// KeySetting describes the setting named key that holds the API key of Claude. The API
// at address tells whether a new one works.
func KeySetting(key, address string) module.Setting {
	return module.Setting{
		Key: key, Title: "Claude API key", Secret: true,
		About: "Lets the bot think. You make one at platform.claude.com, under API keys, and pay there for what the bot uses.",
		Try:   func(ctx context.Context, value string) error { return try(ctx, value, address) },
	}
}

// ModelSetting describes the setting named key that says which model answers.
func ModelSetting(key string) module.Setting {
	return module.Setting{
		Key: key, Title: "Claude model", Choices: []string{"claude-haiku-5-5", "claude-sonnet-5-6", "claude-opus-5-6"},
		About: "Haiku is the cheapest and fastest, and Opus the most capable and the dearest.",
	}
}

// try lists a model, which costs nothing.
func try(ctx context.Context, key, address string) error {
	client := anthropic.NewClient(option.WithAPIKey(key), option.WithBaseURL(address))

	_, err := client.Models.List(ctx, anthropic.ModelListParams{Limit: anthropic.Int(1)})
	if err == nil {
		return nil
	}

	refused, isAnswer := errors.AsType[*anthropic.Error](err)
	if isAnswer && (refused.StatusCode == http.StatusUnauthorized || refused.StatusCode == http.StatusForbidden) {
		return messaging.Refuse("Claude does not accept this key. Copy the whole key again, or make a new one.")
	}

	return fmt.Errorf("ask Claude about a key: %w", err)
}
