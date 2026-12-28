package whatsapp_test

import (
	"testing"

	"go.mau.fi/whatsmeow/proto/waE2E"

	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/whatsapp"
)

const (
	askedID   = "ASKED"
	askedText = "when?"
)

func TestAnAnswerInAGroupQuotesTheMessage(t *testing.T) {
	t.Parallel()

	asked := messaging.Message{ID: askedID, Chat: groupChat, Sender: aliceLID, Group: true, Text: askedText}

	cases := []struct {
		name   string
		answer *waE2E.Message
		refers func(*waE2E.Message) *waE2E.ContextInfo
	}{
		{"text", text("now"), func(sent *waE2E.Message) *waE2E.ContextInfo {
			return sent.GetExtendedTextMessage().GetContextInfo()
		}},
		{"picture", &waE2E.Message{ImageMessage: &waE2E.ImageMessage{}}, func(sent *waE2E.Message) *waE2E.ContextInfo {
			return sent.GetImageMessage().GetContextInfo()
		}},
		{"poll", &waE2E.Message{PollCreationMessage: &waE2E.PollCreationMessage{}}, func(sent *waE2E.Message) *waE2E.ContextInfo {
			return sent.GetPollCreationMessage().GetContextInfo()
		}},
		{
			"sticker with sound",
			&waE2E.Message{AudioStickerMessage: &waE2E.FutureProofMessage{
				Message: &waE2E.Message{StickerMessage: &waE2E.StickerMessage{}},
			}},
			func(sent *waE2E.Message) *waE2E.ContextInfo {
				return sent.GetAudioStickerMessage().GetMessage().GetStickerMessage().GetContextInfo()
			},
		},
	}

	for _, test := range cases {
		quote := test.refers(whatsapp.Replying(test.answer, asked))
		if quote.GetStanzaID() != askedID || quote.GetParticipant() != aliceLID || quote.GetQuotedMessage().GetConversation() != askedText {
			t.Errorf("%s: the answer refers to %v, want the message of Alice", test.name, quote)
		}
	}
}

func TestAReplyKeepsMentionsAndQuotesMediaAlone(t *testing.T) {
	t.Parallel()

	asked := messaging.Message{ID: askedID, Chat: groupChat, Sender: aliceLID, Group: true, Text: askedText}
	mention := &waE2E.ContextInfo{MentionedJID: []string{aliceLID}}

	notifies := whatsapp.Replying(&waE2E.Message{ExtendedTextMessage: &waE2E.ExtendedTextMessage{
		Text: new("now"), ContextInfo: mention,
	}}, asked).GetExtendedTextMessage()
	if got := notifies.GetContextInfo().GetMentionedJID(); len(got) != 1 || got[0] != aliceLID {
		t.Errorf("the reply mentions %v, want Alice as before", got)
	}

	asked.Media = &messaging.Media{Raw: &waE2E.ImageMessage{Caption: new("this"), ContextInfo: mention}}

	picture := whatsapp.Replying(text("a cat"), asked).GetExtendedTextMessage().GetContextInfo().GetQuotedMessage().GetImageMessage()
	if picture.GetCaption() != "this" || picture.GetContextInfo() != nil {
		t.Errorf("the reply quotes %v, want the picture alone", picture)
	}

	if mention.GetMentionedJID() == nil {
		t.Error("quoting changed the message of Alice")
	}

	asked.Group = false

	if private := whatsapp.Replying(text("now"), asked); private.GetConversation() != "now" {
		t.Errorf("sent %v in a direct chat, want a plain message", private)
	}
}
