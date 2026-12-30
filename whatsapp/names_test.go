package whatsapp_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"

	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/whatsapp"
)

const (
	aliceName   = "Alice"
	aliceSaved  = "Alice from work"
	portraitURL = "https://pps.whatsapp.net/alice.jpg"
)

var errOffline = errors.New("offline")

// withAlice is a client whose account has Alice in its contacts as full.
func withAlice(t *testing.T, full string) *whatsapp.Client {
	t.Helper()

	client, _ := pairedOffline(t, filepath.Join(t.TempDir(), "bot.db"))

	err := client.SaveDevice(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	err = errors.Join(
		client.PutLIDMapping(t.Context(), jid(aliceLID), jid(alicePhone)),
		client.SaveContact(t.Context(), jid(alicePhone), "", full),
	)
	if err != nil {
		t.Fatal(err)
	}

	return client
}

// hear returns evt as client hands it to the bot.
func hear(t *testing.T, client *whatsapp.Client, evt *events.Message) messaging.Message {
	t.Helper()

	received := make(chan messaging.Message, 1)

	err := client.Connect(t.Context(), func(got messaging.Event) {
		if message, ok := got.(messaging.MessageReceived); ok {
			received <- message.Message
		}
	})
	if err != nil {
		t.Fatal(err)
	}

	client.Dispatch(evt)

	return <-received
}

func TestSomeoneWhoSentNoNameHasTheOneInTheContacts(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct{ sent, saved, want string }{
		"no name":            {"", aliceSaved, aliceName},
		"a dash":             {"-", aliceSaved, aliceName},
		"a picture before":   {"", "🌻 Alice", aliceName},
		"their own is first": {"Ali", aliceSaved, "Ali"},
		"a stranger":         {"", "", ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			evt := incoming(jid(groupChat), jid(aliceLID), text("hi"))
			evt.Info.PushName = test.sent

			if got := hear(t, withAlice(t, test.saved), evt); got.PushName != test.want {
				t.Errorf("PushName = %q, want %q", got.PushName, test.want)
			}
		})
	}
}

func TestAMentionHasTheNameOfThePerson(t *testing.T) {
	t.Parallel()

	const words = "describe @200000000000001"

	mention := "@" + jid(aliceLID).User
	evt := incoming(jid(groupChat), jid(adminPhone), &waE2E.Message{ExtendedTextMessage: &waE2E.ExtendedTextMessage{
		Text: new("describe " + mention),
		ContextInfo: &waE2E.ContextInfo{
			MentionedJID: []string{aliceLID}, StanzaID: new("MSG0"), Participant: new(aliceLID), QuotedMessage: text(words),
		},
	}})

	got := hear(t, withAlice(t, aliceSaved), evt)
	if want := "describe " + mention + " (Alice)"; got.WithNames(got.Text) != want {
		t.Errorf("WithNames() = %q, want %q", got.WithNames(got.Text), want)
	}

	if got.Mentions[0].Address != alicePhone {
		t.Errorf("the mention is of %q, want the phone number", got.Mentions[0].Address)
	}

	if got.Quoted.PushName != aliceName {
		t.Errorf("the quoted message is of %q, want Alice", got.Quoted.PushName)
	}
}

// album answers every question about a profile picture alike.
type album struct {
	picture *types.ProfilePictureInfo
	err     error
}

func (a album) GetProfilePictureInfo(
	context.Context, types.JID, *whatsmeow.GetProfilePictureParams,
) (*types.ProfilePictureInfo, error) {
	return a.picture, a.err
}

func TestProfilePicture(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		album     album
		want      string
		isRefused bool
	}{
		"shown":     {album{picture: &types.ProfilePictureInfo{URL: portraitURL}}, portraitURL, false},
		"hidden":    {album{err: whatsmeow.ErrProfilePictureUnauthorized}, "", true},
		"none":      {album{err: whatsmeow.ErrProfilePictureNotSet}, "", true},
		"no answer": {album{}, "", true},
		"offline":   {album{err: errOffline}, "", false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			client := openUnpaired(t, filepath.Join(t.TempDir(), "bot.db"))
			client.UsePortraits(test.album)

			got, err := client.ProfilePicture(t.Context(), alicePhone)

			var refusal *messaging.RefusalError
			if got != test.want || errors.As(err, &refusal) != test.isRefused || errors.Is(err, errOffline) != errors.Is(test.album.err, errOffline) {
				t.Errorf("ProfilePicture() = %q, %v", got, err)
			}
		})
	}
}
