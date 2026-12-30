// Package whatsapp lets a bot run on WhatsApp, as a linked device of an account.
// A bot lists Platform. The package implements messaging.Transport over
// whatsmeow, and it is the only one that imports it.
package whatsapp

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"

	"github.com/risinghq/botkit/messaging"
)

// ErrForeignMedia is returned by Download for media another Transport produced.
var ErrForeignMedia = errors.New("media did not come from this client")

const (
	stickerDimension = 512
	stickerMIME      = "image/webp"
)

var (
	_ messaging.Transport   = (*Client)(nil)
	_ messaging.Stickers    = (*Client)(nil)
	_ messaging.AudioSender = (*Client)(nil)
	_ messaging.FileSender  = (*Client)(nil)
	_ messaging.Polls       = (*Client)(nil)
	_ messaging.Self        = (*Client)(nil)
	_ messaging.Identified  = (*Client)(nil)
	_ messaging.Notifier    = (*Client)(nil)
	_ messaging.ReadMarker  = (*Client)(nil)

	_ messaging.Replier        = (*Client)(nil)
	_ messaging.StickerReplier = (*Client)(nil)
	_ messaging.AudioReplier   = (*Client)(nil)
	_ messaging.FileReplier    = (*Client)(nil)
	_ messaging.PollReplier    = (*Client)(nil)
	_ messaging.Portraitist    = (*Client)(nil)
)

// Client is a WhatsApp session whose keys live in the bot's SQLite database.
type Client struct {
	wa *whatsmeow.Client
	// dial opens wa's socket. Tests replace it so nothing leaves the process.
	dial func(ctx context.Context) error
	// reopen opens another Client on the same store. Tests replace it too.
	reopen func(ctx context.Context) (*Client, error)
	// groups reads and changes groups through wa. Tests replace it for the same
	// reason.
	groups groups
	places places
	list   groupList
	roster roster
	// newsletters reads channels through wa. Tests replace it too.
	newsletters newsletters
	portraits   portraits
	// channels holds the invite codes of the channels the bot may post in.
	channels []string
	made     made
	devices  store.DeviceContainer
	// lids is the store's LID-to-phone map. A device only references it once
	// paired, so the client keeps its own handle.
	lids store.LIDStore
	log  *slog.Logger
	// pushName is what people see over the bot's messages. whatsmeow changes its
	// own copy without a lock.
	pushName atomic.Pointer[string]
	gate     gate

	mu      sync.Mutex
	session *session
}

// session is one Connect's event handler and the context whatsmeow's loops
// and the handler's store lookups run under.
type session struct {
	handlerID uint32
	cancel    context.CancelFunc
}

// Open loads the session stored in database, creating whatsmeow's tables on
// first use. It does not connect. log receives whatsmeow's own logs.
func Open(ctx context.Context, database *sql.DB, log *slog.Logger) (*Client, error) {
	// "sqlite3" names whatsmeow's SQL dialect, not the database/sql driver.
	container := sqlstore.NewWithDB(database, "sqlite3", waLogger{log: log, module: "Database"})

	err := container.Upgrade(ctx)
	if err != nil {
		return nil, fmt.Errorf("upgrade whatsapp store: %w", err)
	}

	device, err := container.GetFirstDevice(ctx)
	if err != nil {
		return nil, fmt.Errorf("load whatsapp device: %w", err)
	}

	created, err := openMade(ctx, database)
	if err != nil {
		return nil, err
	}

	nameDevice()

	client := whatsmeow.NewClient(device, waLogger{log: log, module: "Client"})
	// WhatsApp hears that a message arrived only once the bot has taken it, and
	// delivers the others again. The buffer keeps the text of those, because a
	// message can be decrypted only once.
	client.SynchronousAck = true
	client.EnableDecryptedEventBuffer = true
	// When a message cannot be decrypted and its sender does not send it again
	// within seconds, the phone of the account does.
	client.AutomaticMessageRerequestFromPhone = true

	opened := &Client{
		wa:          client,
		dial:        client.ConnectContext,
		reopen:      func(ctx context.Context) (*Client, error) { return Open(ctx, database, log) },
		groups:      server{client},
		newsletters: server{client},
		portraits:   server{client},
		made:        created,
		devices:     container,
		lids:        container.LIDMap,
		log:         log,
	}

	name := device.PushName
	opened.pushName.Store(&name)

	return opened, nil
}

func (c *Client) Connect(ctx context.Context, handle func(messaging.Event)) error {
	if c.wa.Store.ID == nil {
		return &messaging.SessionEndedError{
			Reason: messaging.NotPaired,
			Remedy: "no WhatsApp account is linked; link one on the website of the bot, or with the pair command",
		}
	}

	// Held through the dial so a Disconnect cannot interleave with it.
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.session != nil {
		return messaging.ErrAlreadyConnected
	}

	sessionCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	receive := c.receiver(sessionCtx, c.wa.Store.GetJID(), handle)

	c.gate.open()
	c.session = &session{
		handlerID: c.wa.AddEventHandlerWithSuccessStatus(func(evt any) bool { return c.gate.pass(evt, receive) }),
		cancel:    cancel,
	}

	stopDial := context.AfterFunc(ctx, cancel)
	err := c.dial(sessionCtx)

	if !stopDial() && err == nil {
		// ctx ended as the dial finished and has already cancelled the session.
		err = ctx.Err()
	}

	if err != nil {
		c.endLocked()

		return fmt.Errorf("connect to whatsapp: %w", err)
	}

	return nil
}

func (c *Client) Disconnect() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.endLocked()
}

func (c *Client) OwnAddress() messaging.Address {
	own := c.wa.Store.GetJID()
	if own.IsEmpty() {
		return ""
	}

	return messaging.Address(own.ToNonAD().String())
}

// SelfAddress reports the bot's own WhatsApp address.
func (c *Client) SelfAddress() messaging.Address { return c.OwnAddress() }

// Accounts returns the linked account.
func (c *Client) Accounts() []messaging.Account {
	account := messaging.Account{Service: serviceName, Connected: c.wa.IsLoggedIn(), Linkable: c.wa.Store.ID == nil}

	if name := c.pushName.Load(); name != nil {
		account.Name = *name
	}

	if own := c.wa.Store.GetJID(); !own.IsEmpty() {
		account.Handle = "+" + own.User
	}

	return []messaging.Account{account}
}

// MarkRead implements messaging.ReadMarker.
func (c *Client) MarkRead(ctx context.Context, msg messaging.Message) error {
	sender, err := parseJID(msg.Sender)
	if err != nil {
		return err
	}

	chat, err := parseJID(msg.Chat)
	if err != nil {
		return err
	}

	chat, err = c.chatOnWhatsApp(ctx, chat)
	if err != nil {
		return err
	}

	err = c.wa.MarkRead(ctx, []types.MessageID{msg.ID}, time.Now(), chat, sender)
	if err != nil {
		return fmt.Errorf("send a read receipt: %w", err)
	}

	return nil
}

// EditText replaces the text of sent. WhatsApp drops an edit that arrives more
// than whatsmeow.EditWindow after the message.
func (c *Client) EditText(ctx context.Context, sent messaging.Sent, text string) (messaging.Sent, error) {
	jid, err := parseJID(sent.Chat)
	if err != nil {
		return sent, err
	}

	chat, err := c.chatOnWhatsApp(ctx, jid)
	if err != nil {
		return sent, err
	}

	for _, id := range sent.IDs {
		_, err = c.wa.SendMessage(ctx, jid, c.wa.BuildEdit(chat, id, c.textMessage(ctx, jid, text)), c.marked())
		if err != nil {
			return sent, fmt.Errorf("edit message %s: %w", id, err)
		}
	}

	return sent, nil
}

// withSound is the message of a sticker that plays sound. WhatsApp reads the sound
// only inside an AudioStickerMessage.
func withSound(picture *waE2E.StickerMessage, sound *waE2E.AudioMessage) *waE2E.Message {
	picture.Audio = &waE2E.StickerMessage_AudioMessage{AudioMessage: sound}

	return &waE2E.Message{AudioStickerMessage: &waE2E.FutureProofMessage{
		Message: &waE2E.Message{StickerMessage: picture},
	}}
}

// Limits are those of the WhatsApp apps. A document may be larger, but the library
// holds the whole file in memory.
func (*Client) Limits() messaging.Limits {
	return messaging.Limits{File: 64 << 20, PollOptions: 12, PollQuestion: 255, PollOption: 100} //nolint:mnd // The fields name them.
}

func fileMessage(file messaging.File, uploaded *whatsmeow.UploadResponse) *waE2E.Message {
	var caption *string
	if file.Caption != "" {
		caption = new(format(file.Caption))
	}

	if file.Plays() {
		video := &waE2E.VideoMessage{
			Mimetype:      new(file.MIME),
			Caption:       caption,
			URL:           &uploaded.URL,
			DirectPath:    &uploaded.DirectPath,
			MediaKey:      uploaded.MediaKey,
			FileEncSHA256: uploaded.FileEncSHA256,
			FileSHA256:    uploaded.FileSHA256,
			FileLength:    new(uint64(len(file.Data))),
		}

		if shown := file.Video; shown != nil {
			video.Seconds, video.Width, video.Height = &shown.Seconds, &shown.Width, &shown.Height
			video.JPEGThumbnail = shown.Cover
		}

		return &waE2E.Message{VideoMessage: video}
	}

	document := &waE2E.Message{DocumentMessage: &waE2E.DocumentMessage{
		Mimetype:      new(file.MIME),
		FileName:      new(file.Name),
		Title:         new(file.Name),
		Caption:       caption,
		URL:           &uploaded.URL,
		DirectPath:    &uploaded.DirectPath,
		MediaKey:      uploaded.MediaKey,
		FileEncSHA256: uploaded.FileEncSHA256,
		FileSHA256:    uploaded.FileSHA256,
		FileLength:    new(uint64(len(file.Data))),
	}}
	if caption == nil {
		return document
	}

	// WhatsApp shows the caption of a document only in this wrapper.
	return &waE2E.Message{DocumentWithCaptionMessage: &waE2E.FutureProofMessage{Message: document}}
}

func (c *Client) React(ctx context.Context, msg messaging.Message, emoji string) error {
	chat, err := parseJID(msg.Chat)
	if err != nil {
		return err
	}

	sender, err := parseJID(msg.Sender)
	if err != nil {
		return err
	}

	chat, err = c.chatOnWhatsApp(ctx, chat)
	if err != nil {
		return err
	}

	_, err = c.wa.SendMessage(ctx, chat, c.wa.BuildReaction(chat, sender, msg.ID, emoji))
	if err != nil {
		return fmt.Errorf("react to %s in %s: %w", msg.ID, msg.Chat, err)
	}

	return nil
}

// DeleteMessage needs the bot to be an admin of the group for a message of
// another member.
func (c *Client) DeleteMessage(ctx context.Context, msg messaging.Message) error {
	chat, err := parseJID(msg.Chat)
	if err != nil {
		return err
	}

	sender, err := parseJID(msg.Sender)
	if err != nil {
		return err
	}

	chat, err = c.chatOnWhatsApp(ctx, chat)
	if err != nil {
		return err
	}

	_, err = c.wa.SendMessage(ctx, chat, c.wa.BuildRevoke(chat, sender, msg.ID))
	if err != nil {
		return fmt.Errorf("delete %s in %s: %w", msg.ID, msg.Chat, err)
	}

	return nil
}

func (c *Client) Download(ctx context.Context, media *messaging.Media) ([]byte, error) {
	downloadable, ok := media.Raw.(whatsmeow.DownloadableMessage)
	if !ok {
		return nil, ErrForeignMedia
	}

	data, err := c.wa.Download(ctx, downloadable)
	if err != nil {
		return nil, fmt.Errorf("download %s: %w", media.Kind, err)
	}

	return data, nil
}

func (c *Client) uploadAudio(ctx context.Context, recipient messaging.Address, audio messaging.Audio) (*waE2E.AudioMessage, error) {
	uploaded, err := c.wa.Upload(ctx, audio.Data, whatsmeow.MediaAudio)
	if err != nil {
		return nil, fmt.Errorf("upload audio for %s: %w", recipient, err)
	}

	return &waE2E.AudioMessage{
		Mimetype:      new(audio.MIME),
		URL:           &uploaded.URL,
		DirectPath:    &uploaded.DirectPath,
		MediaKey:      uploaded.MediaKey,
		FileEncSHA256: uploaded.FileEncSHA256,
		FileSHA256:    uploaded.FileSHA256,
		FileLength:    new(uint64(len(audio.Data))),
		PTT:           new(audio.VoiceNote),
		Seconds:       new(audio.Seconds),
	}, nil
}

// endLocked closes the socket and ends the running session, if any. c.mu must
// be held.
func (c *Client) endLocked() {
	if c.session == nil {
		return
	}

	c.wa.Disconnect()
	c.wa.RemoveEventHandler(c.session.handlerID)
	c.session.cancel()
	c.session = nil
}

// forget deletes the device own, which WhatsApp logged out, so that the store
// can link another one. whatsmeow deletes it too, but under the session's
// context, which the bot cancels as soon as it hears of the logout.
func (c *Client) forget(ctx context.Context, own types.JID) {
	err := c.devices.DeleteDevice(context.WithoutCancel(ctx), &store.Device{ID: &own})
	if err != nil {
		c.log.ErrorContext(ctx, "cannot delete the device WhatsApp logged out", "error", err)
	}
}

// receiver hands what happens to the device own to handle.
func (c *Client) receiver(ctx context.Context, own types.JID, handle func(messaging.Event)) func(any) {
	return func(raw any) {
		c.places.follow(raw)
		c.list.follow(raw)
		c.roster.follow(raw)

		if renamed, isName := raw.(*events.PushNameSetting); isName {
			name := renamed.Action.GetName()
			c.pushName.Store(&name)
		}

		if change, isGroup := raw.(*events.GroupInfo); isGroup {
			c.keepPromises(ctx, change)

			for _, joined := range c.joins(ctx, change) {
				handle(joined)
			}

			return
		}

		if _, isLogout := raw.(*events.LoggedOut); isLogout {
			c.forget(ctx, own)
		}

		evt, ok := translate(c.opened(ctx, raw), c.self())
		if !ok {
			return
		}

		if received, isMessage := evt.(messaging.MessageReceived); isMessage {
			c.identify(ctx, &received.Message)
			evt = received
		}

		handle(evt)
	}
}

// identify fills in what the event of msg does not say: the phone numbers
// behind its addresses, the names of the people, and the community its group is in.
func (c *Client) identify(ctx context.Context, msg *messaging.Message) {
	msg.User = c.phoneUser(ctx, msg.User)
	msg.Account = account(msg.User)
	msg.Chat = c.phoneUser(ctx, msg.Chat)
	msg.Community = c.community(ctx, msg.Chat)

	if msg.PushName == "" || msg.PushName == noName {
		msg.PushName = c.nameOf(ctx, msg.User, msg.Sender)
	}

	for index := range msg.Mentions {
		mentioned := &msg.Mentions[index]
		delivered := mentioned.Address
		mentioned.Address = c.phoneUser(ctx, delivered)
		mentioned.Name = c.nameOf(ctx, mentioned.Address, delivered)
	}

	if msg.Quoted != nil {
		msg.Quoted.User = c.phoneUser(ctx, msg.Quoted.User)
		msg.Quoted.PushName = c.nameOf(ctx, msg.Quoted.User, msg.Quoted.Sender)
	}
}

// chatOnWhatsApp is the address WhatsApp itself gives chat. whatsmeow maps the
// recipient of a message to it, but not the chat a reaction or an edit points
// into.
func (c *Client) chatOnWhatsApp(ctx context.Context, chat types.JID) (types.JID, error) {
	if chat.Server != types.DefaultUserServer {
		return chat, nil
	}

	lid, err := c.lids.GetLIDForPN(ctx, chat)
	if err != nil {
		return types.JID{}, fmt.Errorf("look up LID of %s: %w", chat, err)
	}

	if lid.IsEmpty() {
		return chat, nil
	}

	return lid, nil
}

// phoneUser maps a LID user to the phone number whatsmeow learned for it, for
// messages that did not carry the phone number itself.
func (c *Client) phoneUser(ctx context.Context, user messaging.Address) messaging.Address {
	lid, err := types.ParseJID(string(user))
	if err != nil || lid.Server != types.HiddenUserServer {
		return user
	}

	phone, err := c.lids.GetPNForLID(ctx, lid)
	if err != nil {
		c.log.WarnContext(ctx, "look up phone number for LID", "lid", user, "error", err)

		return user
	}

	if phone.IsEmpty() {
		return user
	}

	return messaging.Address(phone.ToNonAD().String())
}

func parseJID(raw messaging.Address) (types.JID, error) {
	jid, err := types.ParseJID(string(raw))
	if err != nil {
		return types.JID{}, fmt.Errorf("parse JID %q: %w", raw, err)
	}

	return jid, nil
}
