package whatsapp

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
)

// The ID of a message is as long as one of WhatsApp Web: its prefix, a random
// part and the mark, which is a hash of the random part and the linked device.
const (
	randomBytes = 5
	markBytes   = 4
)

func (c *Client) self() self {
	return self{phone: c.wa.Store.GetJID(), lid: c.wa.Store.GetLID()}
}

// marked gives a message an ID that wrote recognizes.
func (c *Client) marked() whatsmeow.SendRequestExtra {
	return whatsmeow.SendRequestExtra{ID: c.self().newID()}
}

func (s self) newID() types.MessageID {
	random := make([]byte, randomBytes)
	_, _ = rand.Read(random) // It never fails.

	part := strings.ToUpper(hex.EncodeToString(random))

	return whatsmeow.WebMessageIDPrefix + part + s.markOf(part)
}

// wrote reports whether this linked device sent the message with id. A person
// can use the same account on their phone, and another bot can be linked to it.
func (s self) wrote(id types.MessageID) bool {
	rest, isWeb := strings.CutPrefix(id, whatsmeow.WebMessageIDPrefix)
	if !isWeb || len(rest) != hex.EncodedLen(randomBytes+markBytes) {
		return false
	}

	random, mark := rest[:hex.EncodedLen(randomBytes)], rest[hex.EncodedLen(randomBytes):]

	return mark == s.markOf(random)
}

// markOf needs the device number in phone, which differs in each linked device.
func (s self) markOf(random string) string {
	hash := sha256.Sum256([]byte(s.phone.String() + random))

	return strings.ToUpper(hex.EncodeToString(hash[:markBytes]))
}
