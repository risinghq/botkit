package whatsapp

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waAdv"
	"go.mau.fi/whatsmeow/proto/waCommon"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/proto/waWa6"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
	"google.golang.org/protobuf/proto"

	"github.com/risinghq/botkit/messaging"
)

//nolint:ireturn // messaging.Event is the sealed set translate maps into.
func Translate(evt any, phone, lid types.JID) (messaging.Event, bool) {
	return translate(evt, self{phone: phone, lid: lid})
}

// NewID returns the ID of a message that the linked device phone sends.
func NewID(phone types.JID) types.MessageID { return self{phone: phone}.newID() }

//nolint:ireturn // the tests drive the logger through whatsmeow's interface.
func NewLogger(log *slog.Logger, module string) waLog.Logger {
	return waLogger{log: log, module: module}
}

// PairOffline makes c's device look paired as own and calls dial in place of
// opening whatsmeow's socket.
func (c *Client) PairOffline(own types.JID, dial func(context.Context) error) {
	c.wa.Store.ID = &own
	c.dial = dial
}

// SaveDevice stores c's device, as whatsmeow does once a phone accepts it.
func (c *Client) SaveDevice(ctx context.Context) error {
	c.wa.Store.Account = &waAdv.ADVSignedDeviceIdentity{
		Details:             []byte{},
		AccountSignature:    make([]byte, 64),
		AccountSignatureKey: make([]byte, 32),
		DeviceSignature:     make([]byte, 64),
	}

	err := c.wa.Store.Save(ctx)
	if err != nil {
		return fmt.Errorf("save device: %w", err)
	}

	return nil
}

// PairAccepted runs the pairing of an unpaired c whose phone accepts it as own
// at once, without a socket.
func (c *Client) PairAccepted(ctx context.Context, own types.JID, out *os.File) error {
	c.acceptAs(own)

	return c.pairOnTerminal(ctx, PairOptions{Out: out})
}

// LinkThrough makes c link an account through fresh, which a phone accepts as own
// at once, without a socket.
func (c *Client) LinkThrough(fresh *Client, own types.JID) {
	fresh.acceptAs(own)

	c.reopen = func(context.Context) (*Client, error) { return fresh, nil }
}

func (c *Client) acceptAs(own types.JID) {
	c.dial = func(context.Context) error {
		c.wa.Store.ID = &own
		c.Dispatch(&events.PairSuccess{ID: own})

		return nil
	}
}

// UseGroups makes c read and change groups through server, which answers as
// whatsmeow would.
func (c *Client) UseGroups(server groups) { c.groups = server }

// UseChannels makes c read channels through server, and lets it post in those
// with the given invite codes.
func (c *Client) UseChannels(server newsletters, invites ...string) {
	c.newsletters = server
	c.channels = invites
}

// UsePortraits makes c ask server for profile pictures.
func (c *Client) UsePortraits(server portraits) { c.portraits = server }

// SaveContact stores a person as the phone of the account has them.
func (c *Client) SaveContact(ctx context.Context, person types.JID, first, full string) error {
	err := c.wa.Store.Contacts.PutContactName(ctx, person, first, full)
	if err != nil {
		return fmt.Errorf("save a contact: %w", err)
	}

	return nil
}

// TextMessage returns what SendText sends, or NotifyText when notified has the
// sender.
func (c *Client) TextMessage(ctx context.Context, recipient types.JID, text string, notified ...types.JID) *waE2E.Message {
	return c.textMessage(ctx, recipient, text, notified...)
}

// Replying returns message as c sends it to answer msg.
func Replying(message *waE2E.Message, msg messaging.Message) *waE2E.Message {
	return quoting(message, quoteOf(msg))
}

// SealEdit returns message as WhatsApp encrypts the edit of first, which sender
// wrote in chat.
func (c *Client) SealEdit(ctx context.Context, chat, sender types.JID, first types.MessageID, message *waE2E.Message) (*waE2E.Message, error) {
	err := c.wa.Store.MsgSecrets.PutMessageSecret(ctx, chat, sender, first, make([]byte, 32))
	if err != nil {
		return nil, fmt.Errorf("store the secret: %w", err)
	}

	plain, err := proto.Marshal(message)
	if err != nil {
		return nil, fmt.Errorf("marshal: %w", err)
	}

	//nolint:staticcheck // whatsmeow only reads such an edit.
	payload, nonce, err := c.wa.DangerousInternals().EncryptMsgSecret(ctx, sender, chat, sender, first, whatsmeow.EncSecretMessageEdit, plain)
	if err != nil {
		return nil, fmt.Errorf("encrypt: %w", err)
	}

	return &waE2E.Message{SecretEncryptedMessage: &waE2E.SecretEncryptedMessage{
		TargetMessageKey: &waCommon.MessageKey{ID: &first, Participant: new(sender.String()), RemoteJID: new(chat.String())},
		EncPayload:       payload,
		EncIV:            nonce,
		SecretEncType:    waE2E.SecretEncryptedMessage_MESSAGE_EDIT.Enum(),
	}}, nil
}

// Dispatch hands evt to the handlers whatsmeow has registered, as its socket
// would. It reports whether they took it, which is when whatsmeow sends a receipt.
func (c *Client) Dispatch(evt any) (taken bool) {
	//nolint:staticcheck // the only way to reach whatsmeow's handlers without a socket.
	return !c.wa.DangerousInternals().DispatchEvent(evt)
}

func (c *Client) PutLIDMapping(ctx context.Context, lid, phone types.JID) error {
	err := c.lids.PutLIDMapping(ctx, lid, phone)
	if err != nil {
		return fmt.Errorf("put LID mapping: %w", err)
	}

	return nil
}

// Registration returns what c sends WhatsApp to link a new device.
func (c *Client) Registration() *waWa6.ClientPayload { return c.wa.Store.GetClientPayload() }

func (c *Client) IsConnected() bool { return c.wa.IsConnected() }
