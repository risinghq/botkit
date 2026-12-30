package whatsapp

import (
	"cmp"
	"context"
	"strings"
	"unicode"

	"go.mau.fi/whatsmeow/types"

	"github.com/risinghq/botkit/messaging"
)

// noName is what WhatsApp sends for a person who set no name.
const noName = "-"

// name returns what the account knows a person by, or their number.
func (c *Client) name(ctx context.Context, user messaging.Address, jid types.JID) string {
	known := c.knownName(ctx, user, jid)
	if known != "" {
		return known
	}

	phone, err := parseJID(user)
	if err != nil {
		phone = jid
	}

	if phone.Server == types.DefaultUserServer {
		return "+" + phone.User
	}

	return phone.User
}

// knownName is the name a person set or, for one who never sent theirs, the first
// word of the name they have in the contacts of the account. The rest of that name
// is a note of the account's owner. It is "" for a stranger.
func (c *Client) knownName(ctx context.Context, user messaging.Address, jid types.JID) string {
	// An unpaired device has no contacts.
	contacts := c.wa.Store.Contacts
	if contacts == nil {
		return ""
	}

	var business, saved string

	for _, address := range addressesOf(user, jid) {
		contact, err := contacts.GetContact(ctx, address)
		if err != nil {
			c.log.WarnContext(ctx, "look up contact", "jid", address, "error", err)

			return ""
		}

		if contact.PushName != "" && contact.PushName != noName {
			return contact.PushName
		}

		business = cmp.Or(business, contact.BusinessName)
		saved = cmp.Or(saved, firstWord(contact.FullName))
	}

	return cmp.Or(business, saved)
}

// addressesOf are the addresses that the contacts may have a person under.
func addressesOf(user messaging.Address, jid types.JID) []types.JID {
	phone, err := parseJID(user)
	if err != nil {
		return []types.JID{jid.ToNonAD()}
	}

	return []types.JID{phone.ToNonAD(), jid.ToNonAD()}
}

// nameOf is the knownName of who has the address that WhatsApp delivered.
func (c *Client) nameOf(ctx context.Context, user, delivered messaging.Address) string {
	jid, err := parseJID(delivered)
	if err != nil {
		return ""
	}

	return c.knownName(ctx, user, jid)
}

// firstWord is the first word of name with a letter in it.
func firstWord(name string) string {
	for word := range strings.FieldsSeq(name) {
		if strings.ContainsFunc(word, unicode.IsLetter) {
			return word
		}
	}

	return ""
}
