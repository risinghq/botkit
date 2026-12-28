package whatsapp

import (
	"context"
	"fmt"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"

	"github.com/risinghq/botkit/messaging"
)

// Each kind of message is sent by one method that takes the message it quotes.
// Send passes none, and Reply passes the one it answers.

func (c *Client) SendText(ctx context.Context, recipient messaging.Address, text string) (messaging.Sent, error) {
	return c.sendText(ctx, recipient, text, nil)
}

func (c *Client) ReplyText(ctx context.Context, msg messaging.Message, text string) (messaging.Sent, error) {
	return c.sendText(ctx, msg.Chat, text, quoteOf(msg))
}

// NotifyText implements messaging.Notifier.
func (c *Client) NotifyText(ctx context.Context, msg messaging.Message, text string) (messaging.Sent, error) {
	sender, err := parseJID(msg.Sender)
	if err != nil {
		return messaging.Sent{}, err
	}

	return c.sendText(ctx, msg.Chat, text, quoteOf(msg), sender)
}

func (c *Client) SendImage(ctx context.Context, recipient messaging.Address, img messaging.Image) error {
	return c.sendImage(ctx, recipient, img, nil)
}

func (c *Client) ReplyImage(ctx context.Context, msg messaging.Message, img messaging.Image) error {
	return c.sendImage(ctx, msg.Chat, img, quoteOf(msg))
}

func (c *Client) SendSticker(ctx context.Context, recipient messaging.Address, sticker messaging.Sticker) error {
	return c.sendSticker(ctx, recipient, sticker, nil)
}

func (c *Client) ReplySticker(ctx context.Context, msg messaging.Message, sticker messaging.Sticker) error {
	return c.sendSticker(ctx, msg.Chat, sticker, quoteOf(msg))
}

func (c *Client) SendAudio(ctx context.Context, recipient messaging.Address, audio messaging.Audio) error {
	return c.sendAudio(ctx, recipient, audio, nil)
}

func (c *Client) ReplyAudio(ctx context.Context, msg messaging.Message, audio messaging.Audio) error {
	return c.sendAudio(ctx, msg.Chat, audio, quoteOf(msg))
}

func (c *Client) SendFile(ctx context.Context, recipient messaging.Address, file messaging.File) error {
	return c.sendFile(ctx, recipient, file, nil)
}

func (c *Client) ReplyFile(ctx context.Context, msg messaging.Message, file messaging.File) error {
	return c.sendFile(ctx, msg.Chat, file, quoteOf(msg))
}

func (c *Client) SendPoll(ctx context.Context, recipient messaging.Address, poll messaging.Poll) error {
	return c.sendPoll(ctx, recipient, poll, nil)
}

func (c *Client) ReplyPoll(ctx context.Context, msg messaging.Message, poll messaging.Poll) error {
	return c.sendPoll(ctx, msg.Chat, poll, quoteOf(msg))
}

func (c *Client) sendImage(ctx context.Context, recipient messaging.Address, img messaging.Image, quote *waE2E.ContextInfo) error {
	jid, err := parseJID(recipient)
	if err != nil {
		return err
	}

	// A channel takes unencrypted media, which needs another upload.
	if jid.Server == types.NewsletterServer {
		return errImageInChannel
	}

	uploaded, err := c.wa.Upload(ctx, img.Data, whatsmeow.MediaImage)
	if err != nil {
		return fmt.Errorf("upload image for %s: %w", recipient, err)
	}

	msg := &waE2E.ImageMessage{
		Mimetype:      new(img.MIME),
		URL:           &uploaded.URL,
		DirectPath:    &uploaded.DirectPath,
		MediaKey:      uploaded.MediaKey,
		FileEncSHA256: uploaded.FileEncSHA256,
		FileSHA256:    uploaded.FileSHA256,
		FileLength:    new(uint64(len(img.Data))),
	}
	if img.Caption != "" {
		msg.Caption = new(format(img.Caption))
	}

	_, err = c.wa.SendMessage(ctx, jid, quoting(&waE2E.Message{ImageMessage: msg}, quote), c.marked())
	if err != nil {
		return fmt.Errorf("send image to %s: %w", recipient, err)
	}

	return nil
}

func (c *Client) sendSticker(ctx context.Context, recipient messaging.Address, sticker messaging.Sticker, quote *waE2E.ContextInfo) error {
	jid, err := parseJID(recipient)
	if err != nil {
		return err
	}

	if jid.Server == types.NewsletterServer {
		return errStickerInChannel
	}

	uploaded, err := c.wa.Upload(ctx, sticker.Data, whatsmeow.MediaImage)
	if err != nil {
		return fmt.Errorf("upload sticker for %s: %w", recipient, err)
	}

	picture := &waE2E.StickerMessage{
		Mimetype:      new(stickerMIME),
		URL:           &uploaded.URL,
		DirectPath:    &uploaded.DirectPath,
		MediaKey:      uploaded.MediaKey,
		FileEncSHA256: uploaded.FileEncSHA256,
		FileSHA256:    uploaded.FileSHA256,
		FileLength:    new(uint64(len(sticker.Data))),
		Width:         new(uint32(stickerDimension)),
		Height:        new(uint32(stickerDimension)),
		IsAnimated:    new(sticker.Animated),
	}

	msg := &waE2E.Message{StickerMessage: picture}

	if sticker.Sound != nil {
		sound, err := c.uploadAudio(ctx, recipient, *sticker.Sound)
		if err != nil {
			return err
		}

		msg = withSound(picture, sound)
	}

	_, err = c.wa.SendMessage(ctx, jid, quoting(msg, quote), c.marked())
	if err != nil {
		return fmt.Errorf("send sticker to %s: %w", recipient, err)
	}

	return nil
}

func (c *Client) sendAudio(ctx context.Context, recipient messaging.Address, audio messaging.Audio, quote *waE2E.ContextInfo) error {
	jid, err := parseJID(recipient)
	if err != nil {
		return err
	}

	if jid.Server == types.NewsletterServer {
		return errAudioInChannel
	}

	msg, err := c.uploadAudio(ctx, recipient, audio)
	if err != nil {
		return err
	}

	_, err = c.wa.SendMessage(ctx, jid, quoting(&waE2E.Message{AudioMessage: msg}, quote), c.marked())
	if err != nil {
		return fmt.Errorf("send audio to %s: %w", recipient, err)
	}

	return nil
}

// sendFile sends a video or a document.
func (c *Client) sendFile(ctx context.Context, recipient messaging.Address, file messaging.File, quote *waE2E.ContextInfo) error {
	jid, err := parseJID(recipient)
	if err != nil {
		return err
	}

	if jid.Server == types.NewsletterServer {
		return errFileInChannel
	}

	kind := whatsmeow.MediaDocument
	if file.Plays() {
		kind = whatsmeow.MediaVideo
	}

	uploaded, err := c.wa.Upload(ctx, file.Data, kind)
	if err != nil {
		return fmt.Errorf("upload file for %s: %w", recipient, err)
	}

	_, err = c.wa.SendMessage(ctx, jid, quoting(fileMessage(file, &uploaded), quote), c.marked())
	if err != nil {
		return fmt.Errorf("send file to %s: %w", recipient, err)
	}

	return nil
}

// sendPoll sends a poll of WhatsApp.
func (c *Client) sendPoll(ctx context.Context, recipient messaging.Address, poll messaging.Poll, quote *waE2E.ContextInfo) error {
	jid, err := parseJID(recipient)
	if err != nil {
		return err
	}

	choices := 1
	if poll.Several {
		choices = len(poll.Options)
	}

	_, err = c.wa.SendMessage(ctx, jid, quoting(c.wa.BuildPollCreation(poll.Question, poll.Options, choices), quote), c.marked())
	if err != nil {
		return fmt.Errorf("send poll to %s: %w", recipient, err)
	}

	return nil
}

// sendText sends text, and notifies members of a group whom it does not name.
func (c *Client) sendText(
	ctx context.Context, recipient messaging.Address, text string, quote *waE2E.ContextInfo, notified ...types.JID,
) (messaging.Sent, error) {
	jid, err := parseJID(recipient)
	if err != nil {
		return messaging.Sent{}, err
	}

	// Asked again for a scheduled post, which may be older than the setting.
	if jid.Server == types.NewsletterServer {
		err = c.checkChannel(ctx, jid)
		if err != nil {
			return messaging.Sent{}, err
		}
	}

	response, err := c.wa.SendMessage(ctx, jid, quoting(c.textMessage(ctx, jid, text, notified...), quote), c.marked())
	if err != nil {
		return messaging.Sent{}, fmt.Errorf("send text to %s: %w", recipient, err)
	}

	return messaging.Sent{Chat: recipient, IDs: []string{response.ID}}, nil
}

// quoteOf makes an answer a reply to msg. It is nil in a direct chat, where nobody
// else writes in between.
func quoteOf(msg messaging.Message) *waE2E.ContextInfo {
	if !msg.Group || msg.ID == "" {
		return nil
	}

	return &waE2E.ContextInfo{
		StanzaID:      new(msg.ID),
		Participant:   new(string(msg.Sender)),
		QuotedMessage: quotable(msg),
	}
}

// quotable is msg as WhatsApp shows it over a reply, without what msg itself
// quotes.
func quotable(msg messaging.Message) *waE2E.Message {
	if msg.Media != nil {
		if shown := mediaMessage(msg.Media.Raw); shown != nil {
			shown = proto.CloneOf(shown)
			*contextOf(shown) = nil

			return shown
		}
	}

	return &waE2E.Message{Conversation: new(msg.Text)}
}

func mediaMessage(raw any) *waE2E.Message {
	switch media := raw.(type) {
	case *waE2E.ImageMessage:
		return &waE2E.Message{ImageMessage: media}
	case *waE2E.VideoMessage:
		return &waE2E.Message{VideoMessage: media}
	case *waE2E.DocumentMessage:
		return &waE2E.Message{DocumentMessage: media}
	case *waE2E.AudioMessage:
		return &waE2E.Message{AudioMessage: media}
	case *waE2E.StickerMessage:
		return &waE2E.Message{StickerMessage: media}
	default:
		return nil
	}
}

// quoting returns message as a reply, unless quote is nil. Whom message mentions
// stays.
func quoting(message *waE2E.Message, quote *waE2E.ContextInfo) *waE2E.Message {
	if quote == nil {
		return message
	}

	if message.Conversation != nil {
		message = &waE2E.Message{ExtendedTextMessage: &waE2E.ExtendedTextMessage{Text: message.Conversation}}
	}

	if refers := contextOf(unwrap(message)); refers != nil {
		quote.MentionedJID = (*refers).GetMentionedJID()
		*refers = quote
	}

	return message
}
