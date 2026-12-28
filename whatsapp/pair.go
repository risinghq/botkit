package whatsapp

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"regexp"
	"sync"
	"time"

	"github.com/mdp/qrterminal/v3"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waCompanionReg"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/types/events"
	"golang.org/x/term"

	"github.com/risinghq/botkit/messaging"
)

const (
	// deviceOS and the Chrome platform type are the name the phone's
	// linked-devices list shows. WhatsApp stores it when the device is linked,
	// so a linked device keeps its name until it is paired again.
	deviceOS = "Mac OS"

	// pairDisplayName is the same name for a pairing code, which WhatsApp
	// validates as "Browser (OS)".
	pairDisplayName = "Chrome (" + deviceOS + ")"

	// loginTimeout is how long a new device has to log in after the phone
	// accepted it.
	loginTimeout = time.Minute
)

// nameDevice replaces whatsmeow's own name in the registration. whatsmeow keeps
// it in a package variable, so it is written once for the whole process.
//
//nolint:gochecknoglobals // the once has to be as wide as the variable it guards.
var nameDevice = sync.OnceFunc(func() {
	store.DeviceProps.Os = new(deviceOS)
	store.DeviceProps.PlatformType = waCompanionReg.DeviceProps_CHROME.Enum()
})

var (
	// ErrNotTerminal is returned by Pair when stdin or stdout is not a
	// terminal, so nobody could scan the code.
	ErrNotTerminal = errors.New("pairing needs an interactive terminal on stdin and stdout")

	// ErrAlreadyPaired is returned by Pair when the store already holds a
	// device. Pairing again would replace it.
	ErrAlreadyPaired = errors.New("the store already holds a paired device")

	// ErrInvalidPhone is returned by Pair for a phone number that is not "+"
	// followed by digits.
	ErrInvalidPhone = errors.New("phone must be an international number: + followed by digits")

	// ErrPairTimeout is returned by Pair when the codes expire unused.
	ErrPairTimeout = errors.New("pairing timed out")

	// ErrPairFailed is returned by Pair when WhatsApp ends the pairing.
	ErrPairFailed = errors.New("pairing failed")
)

var phonePattern = regexp.MustCompile(`^\+\d{7,15}$`)

// PairOptions says how Pair talks to the operator.
type PairOptions struct {
	// Phone is the account's number, "+" and digits. Pair shows a pairing code
	// to type on that phone. Empty shows a QR code to scan instead.
	Phone string
	// In and Out are the operator's terminal. Pair refuses anything else.
	In, Out *os.File
}

// Pair links a new device to a WhatsApp account and stores its keys in
// database. It returns once the new device has logged in, or with an error.
//
// It refuses before opening the store or any connection when In or Out is not
// a terminal, or Phone is malformed, and before connecting when the store
// already holds a device.
func Pair(ctx context.Context, database *sql.DB, log *slog.Logger, opts PairOptions) error {
	if opts.Phone != "" && !phonePattern.MatchString(opts.Phone) {
		return fmt.Errorf("%w: %q", ErrInvalidPhone, opts.Phone)
	}

	if !term.IsTerminal(int(opts.In.Fd())) || !term.IsTerminal(int(opts.Out.Fd())) {
		return ErrNotTerminal
	}

	client, err := Open(ctx, database, log)
	if err != nil {
		return err
	}

	if client.wa.Store.ID != nil {
		return fmt.Errorf("%w: %s", ErrAlreadyPaired, client.OwnAddress())
	}

	return client.pairOnTerminal(ctx, opts)
}

func (c *Client) pairOnTerminal(ctx context.Context, opts PairOptions) error {
	err := c.pair(ctx, opts.Phone, func(step messaging.LinkStep) error { return printStep(opts.Out, step) })
	if err != nil {
		return err
	}

	return printLine(opts.Out, "Paired as "+string(c.OwnAddress())+".")
}

// pair links the device of c to the account of phone, or to that of the phone
// that scans the code when phone is empty. It returns once the device has logged
// in.
func (c *Client) pair(ctx context.Context, phone string, show func(messaging.LinkStep) error) error {
	login, unwatch := c.watchLogin()
	defer unwatch()

	// The channel must exist before Connect: it listens for the events the
	// dial produces.
	items, err := c.wa.GetQRChannel(ctx)
	if err != nil {
		return fmt.Errorf("listen for pairing events: %w", err)
	}

	err = c.dial(ctx)
	if err != nil {
		return fmt.Errorf("connect to whatsapp: %w", err)
	}

	defer c.wa.Disconnect()

	codeShown := false

	for {
		// One pairing code covers the whole window, so later QR items add nothing.
		item, err := nextPairItem(ctx, items, codeShown && phone != "")
		if err != nil {
			return err
		}

		step, err := c.onPairItem(ctx, item, phone)
		if err != nil {
			return err
		}

		err = show(step)
		if err != nil {
			return err
		}

		if step.Accepted {
			return c.finishLogin(ctx, login)
		}

		codeShown = true
	}
}

func nextPairItem(ctx context.Context, items <-chan whatsmeow.QRChannelItem, skipCodes bool) (whatsmeow.QRChannelItem, error) {
	for {
		select {
		case <-ctx.Done():
			return whatsmeow.QRChannelItem{}, fmt.Errorf("pair: %w", context.Cause(ctx))
		case item, open := <-items:
			if !open {
				return whatsmeow.QRChannelItem{}, ErrPairFailed
			}

			if skipCodes && item.Event == whatsmeow.QRChannelEventCode {
				continue
			}

			return item, nil
		}
	}
}

// watchLogin reports how the first login of a new device ends, until the caller
// calls unwatch.
//
// WhatsApp closes the socket once the phone accepts the device, and expects it
// to connect again and log in. It removes a device that does not, so pair stays
// connected until this reports.
func (c *Client) watchLogin() (login <-chan any, unwatch func()) {
	reported := make(chan any, 1)
	handler := c.wa.AddEventHandler(func(evt any) {
		switch evt.(type) {
		case *events.Connected, *events.LoggedOut, *events.ConnectFailure, *events.TemporaryBan:
			select {
			case reported <- evt:
			default:
			}
		}
	})

	return reported, func() { c.wa.RemoveEventHandler(handler) }
}

// finishLogin waits for the device the phone accepted to log in.
func (c *Client) finishLogin(ctx context.Context, login <-chan any) error {
	ctx, cancel := context.WithTimeout(ctx, loginTimeout)
	defer cancel()

	select {
	case <-ctx.Done():
		return fmt.Errorf("%w: the new device did not log in: %w", ErrPairFailed, context.Cause(ctx))
	case evt := <-login:
		if _, ok := evt.(*events.Connected); !ok {
			return fmt.Errorf("%w: WhatsApp refused the new device: %T", ErrPairFailed, evt)
		}

		return nil
	}
}

// onPairItem returns what the operator has to do next, or how the pairing failed.
func (c *Client) onPairItem(ctx context.Context, item whatsmeow.QRChannelItem, phone string) (messaging.LinkStep, error) {
	switch item.Event {
	case whatsmeow.QRChannelEventCode:
		if phone == "" {
			return messaging.LinkStep{Scan: item.Code}, nil
		}

		code, err := c.wa.PairPhone(ctx, phone, true, whatsmeow.PairClientChrome, pairDisplayName)
		if err != nil {
			return messaging.LinkStep{}, fmt.Errorf("%w: request pairing code: %w", ErrPairFailed, err)
		}

		return messaging.LinkStep{Type: code}, nil
	case whatsmeow.QRChannelSuccess.Event:
		return messaging.LinkStep{Accepted: true}, nil
	case whatsmeow.QRChannelTimeout.Event:
		return messaging.LinkStep{}, ErrPairTimeout
	case whatsmeow.QRChannelEventError:
		return messaging.LinkStep{}, fmt.Errorf("%w: %w", ErrPairFailed, item.Error)
	default:
		return messaging.LinkStep{}, fmt.Errorf("%w: %s", ErrPairFailed, item.Event)
	}
}

func printStep(out *os.File, step messaging.LinkStep) error {
	switch {
	case step.Accepted:
		return printLine(out, "The phone accepted. Logging in.")
	case step.Type != "":
		return printLine(out, "Enter this code in WhatsApp: Settings, Linked devices, Link with phone number: "+step.Type)
	default:
		qrterminal.GenerateHalfBlock(step.Scan, qrterminal.L, out)

		return printLine(out, "Scan the code in WhatsApp: Settings, Linked devices, Link a device.")
	}
}

func printLine(out *os.File, text string) error {
	_, err := fmt.Fprintln(out, text)
	if err != nil {
		return fmt.Errorf("write to terminal: %w", err)
	}

	return nil
}
