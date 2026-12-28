package whatsapp_test

import (
	"testing"

	"go.mau.fi/whatsmeow/proto/waE2E"

	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/whatsapp"
)

func TestAnEncryptedEditIsReadAsOne(t *testing.T) {
	t.Parallel()

	client, received := savedInGroup(t)

	const words = "why? @51900000000"

	for _, tagging := range []*waE2E.Message{
		{ExtendedTextMessage: &waE2E.ExtendedTextMessage{
			Text: new(words), ContextInfo: &waE2E.ContextInfo{MentionedJID: []string{ownPhone}},
		}},
		text(words),
	} {
		sealed, err := client.SealEdit(t.Context(), jid(groupChat), jid(aliceLID), "FIRST", tagging)
		if err != nil {
			t.Fatal(err)
		}

		client.Dispatch(incoming(jid(groupChat), jid(aliceLID), sealed))

		select {
		case msg := <-received:
			if !msg.Edited || msg.ID != "FIRST" || msg.Text != words || msg.Tag != "@51900000000" {
				t.Errorf("received %+v, want the edit of FIRST that tags the bot", msg)
			}
		default:
			t.Fatal("the edit was dropped")
		}
	}
}

// savedInGroup returns a connected client with a stored device, which keeps the
// secrets of messages, and what it receives.
func savedInGroup(t *testing.T) (client *whatsapp.Client, received chan messaging.Message) {
	t.Helper()

	client = inGroup(t, newGroup())
	received = make(chan messaging.Message, 2)

	// The secrets of messages are kept with the device.
	err := client.SaveDevice(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	err = client.Connect(t.Context(), func(evt messaging.Event) {
		if got, ok := evt.(messaging.MessageReceived); ok {
			received <- got.Message
		}
	})
	if err != nil {
		t.Fatal(err)
	}

	return client, received
}
