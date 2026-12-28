package azumi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

const (
	hearingFeature = "listening"

	// hearingTimeout leaves the model time to answer someone who still waits.
	hearingTimeout = 2 * time.Minute
	// hearingLimit is how many characters of a recording the model reads, which is
	// about ten minutes of speech.
	hearingLimit = 10_000

	hearingGuide = `Voice messages:
- You read what a voice message says. One that someone sends you is what they say to you, so answer it as if they had typed it.
- A machine wrote the words down, and may have misheard some. Go by what the person most likely said. Ask only when you cannot tell what they want.
- When you could not hear one, say so in a few words and ask them to send it again or to write it.`
)

var errRecordingTooBig = errors.New("the recording is too big")

// hearing writes down the recordings that people send to the bot, or ask it about.
// It opens no other.
type hearing struct {
	speech   module.Transcriber
	switches *module.Switches
	log      *slog.Logger
}

func (h hearing) module() module.Module {
	return module.Module{
		Name: hearingFeature, About: "Understands voice messages that reply to it, and those that someone asks it about.", Guide: hearingGuide,
		Needs: unmet(need{h.speech != nil, "a server that listens, under Settings"}),
	}
}

// hears reports whether the bot can listen to media. Without a server the feature
// lacks what it needs, so it is off.
func (h hearing) hears(media *messaging.Media) bool {
	return media != nil && media.IsAudio() && h.switches.On(hearingFeature)
}

// describe says what an attachment is, with the words of a recording. One that
// cannot be heard must not cost the answer, so the model learns of it instead.
func (h hearing) describe(ctx context.Context, chat *messaging.Chat, media *messaging.Media) string {
	if !h.hears(media) {
		return describe(media)
	}

	said, err := h.writeDown(ctx, chat, media)

	switch {
	case errors.Is(err, errRecordingTooBig):
		return "a recording that is too long for you to hear"
	case err != nil:
		h.log.WarnContext(ctx, "could not hear a recording", "error", err)

		return "a voice message that you could not hear this time"
	case said == "":
		return "a recording in which nobody speaks"
	}

	if kept := firstOf(said, hearingLimit); kept != said {
		return fmt.Sprintf("a voice message, which goes on after these words: %q", kept)
	}

	return fmt.Sprintf("a voice message that says: %q", said)
}

func (h hearing) writeDown(ctx context.Context, chat *messaging.Chat, recording *messaging.Media) (string, error) {
	data, err := chat.Download(ctx, recording)
	if err != nil {
		return "", fmt.Errorf("fetch the recording: %w", err)
	}

	if len(data) > module.MaxRecordingMB<<20 {
		return "", errRecordingTooBig
	}

	listening, cancel := context.WithTimeout(ctx, hearingTimeout)
	defer cancel()

	said, err := h.speech.Transcribe(listening, data, recording.MIME)
	if err != nil {
		return "", fmt.Errorf("write down the recording: %w", err)
	}

	return said, nil
}
