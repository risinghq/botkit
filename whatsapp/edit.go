package whatsapp

import (
	"context"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types/events"
)

// opened decrypts an edit that WhatsApp encrypts with the secret of the first
// version, and returns it as the event of a plain edit. It returns any other
// event as it is.
func (c *Client) opened(ctx context.Context, raw any) any {
	evt, isMessage := raw.(*events.Message)
	if !isMessage {
		return raw
	}

	sealed := evt.Message.GetSecretEncryptedMessage()
	if sealed.GetSecretEncType() != waE2E.SecretEncryptedMessage_MESSAGE_EDIT {
		return raw
	}

	message, err := c.wa.DecryptSecretEncryptedMessage(ctx, evt)
	if err != nil {
		c.log.WarnContext(ctx, "cannot read an edited message", "id", sealed.GetTargetMessageKey().GetID(), "error", err)

		return raw
	}

	if message.GetProtocolMessage() == nil {
		message = &waE2E.Message{ProtocolMessage: &waE2E.ProtocolMessage{
			Type:          waE2E.ProtocolMessage_MESSAGE_EDIT.Enum(),
			Key:           sealed.GetTargetMessageKey(),
			EditedMessage: message,
		}}
	}

	plain := *evt
	plain.Message = message

	return &plain
}
