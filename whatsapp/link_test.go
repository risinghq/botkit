package whatsapp_test

import (
	"errors"
	"path/filepath"
	"testing"

	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"

	"github.com/risinghq/botkit/messaging"
)

// The device of a running Client is spent after a logout, so Link has to leave it
// alone and use a new one.
func TestLinkGivesTheAccountToAnotherClient(t *testing.T) {
	t.Parallel()

	running := openUnpaired(t, filepath.Join(t.TempDir(), "bot.db"))
	fresh := openUnpaired(t, filepath.Join(t.TempDir(), "fresh.db"))
	running.LinkThrough(fresh, types.NewJID("51900000000", types.DefaultUserServer))

	accepted := false

	err := running.Link(t.Context(), messaging.Linking{}, func(step messaging.LinkStep) error {
		accepted = accepted || step.Accepted

		fresh.Dispatch(&events.Connected{})

		return nil
	})
	if err != nil || !accepted {
		t.Fatalf("Link() = %v, accepted %v, want the account linked", err, accepted)
	}

	if own := running.OwnAddress(); own != "" {
		t.Errorf("the running client is now %s, want it untouched", own)
	}

	if own := fresh.OwnAddress(); own != "51900000000@s.whatsapp.net" {
		t.Errorf("the new client is %q, want the account", own)
	}
}

func TestLinkTellsTheOperatorWhatIsWrong(t *testing.T) {
	t.Parallel()

	client := openUnpaired(t, filepath.Join(t.TempDir(), "bot.db"))

	err := client.Link(t.Context(), messaging.Linking{Phone: "999999999"}, nil)
	if _, refused := errors.AsType[*messaging.RefusalError](err); !refused {
		t.Errorf("Link() = %v, want a refusal", err)
	}
}
