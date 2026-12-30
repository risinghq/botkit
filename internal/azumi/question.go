package azumi

import (
	"context"
	"fmt"

	"github.com/risinghq/botkit/ai"
	"github.com/risinghq/botkit/internal/sticker"
	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

// question is what the model reads of msg: its text and what is attached to it, and
// the message that it replies to.
func (a *answers) question(ctx context.Context, msg messaging.Message, chat *messaging.Chat) ai.Question {
	asked := ai.Question{At: msg.Time, From: module.Preview(msg.PushName), Text: msg.WithNames(msg.WithoutTag())}
	if asked.Text == "" {
		asked.Text = a.wordless(msg)
	}

	if msg.Media != nil {
		asked.Text = fmt.Sprintf("(sent with %s)\n%s", a.hearing.describe(ctx, chat, msg.Media), asked.Text)
	}

	shown := msg.Media

	if msg.Quoted != nil && a.switches.On(quotedFeature) {
		attached := ""
		if msg.Quoted.Media != nil {
			attached = a.hearing.describe(ctx, chat, msg.Quoted.Media)
		}

		asked.Text = replyingTo(msg.Quoted, attached) + "\n" + asked.Text

		if !isPicture(shown) {
			shown = msg.Quoted.Media
		}
	}

	if isPicture(shown) {
		asked = a.show(ctx, asked, chat, shown)
	}

	return asked
}

// wordless stands for the text of msg, which has none. A bare tag on a picture asks
// for a sticker of it, but a voice message has its own words.
func (a *answers) wordless(msg messaging.Message) string {
	isBareTag := msg.Tag != "" && !a.hearing.hears(msg.Media)
	if isBareTag && sticker.AttachedTo(msg, sticker.IsVisual) != nil && a.switches.On(makingFeature) {
		return "(no text: they want a sticker of it)"
	}

	return "(no text)"
}

// show adds a picture to the question. One that cannot be shown must not cost the
// answer, so the model learns of it instead.
func (a *answers) show(ctx context.Context, asked ai.Question, chat *messaging.Chat, media *messaging.Media) ai.Question {
	data, err := chat.Download(ctx, media)
	if err == nil {
		asked.Picture, err = ai.NewPicture(data)
	}

	if err != nil {
		a.log.WarnContext(ctx, "could not show a picture to the model", "error", err)

		asked.Text += "\n(You cannot see the " + string(media.Kind) + ": it did not open.)"
	}

	return asked
}

func isPicture(media *messaging.Media) bool {
	return media != nil && (media.Kind == messaging.MediaImage || media.Kind == messaging.MediaSticker)
}

// replyingTo says what the person replies to. What is attached to it is described in
// attached, which is empty without anything.
func replyingTo(quoted *messaging.Quoted, attached string) string {
	replied := "replying to"

	switch {
	case quoted.FromBot:
		replied = "replying to your own message"
	case quoted.PushName != "" && attached == "":
		replied += " " + module.Preview(quoted.PushName)
	case quoted.PushName != "":
		replied += " " + module.Preview(quoted.PushName) + ", who sent"
	}

	if attached == "" {
		return fmt.Sprintf("(%s: %q)", replied, quoted.Text)
	}

	if quoted.FromBot {
		replied += ","
	}

	if quoted.Text == "" {
		return fmt.Sprintf("(%s %s)", replied, attached)
	}

	return fmt.Sprintf("(%s %s, with the text: %q)", replied, attached, quoted.Text)
}

// describe says what an attachment is, and whether the model can tell what is in it.
func describe(media *messaging.Media) string {
	if media.IsAudio() {
		return "a voice message or a recording, which you cannot hear"
	}

	switch media.Kind {
	case messaging.MediaImage:
		return "a picture"
	case messaging.MediaSticker:
		return "a sticker"
	case messaging.MediaVideo:
		return "a video, which you cannot see"
	case messaging.MediaAudio, messaging.MediaDocument:
	}

	return "a document, which you cannot open"
}
