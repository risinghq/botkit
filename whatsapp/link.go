package whatsapp

import (
	"context"
	"errors"
	"fmt"

	"github.com/risinghq/botkit/messaging"
)

var _ messaging.Linker = (*Client)(nil)

// Link links a new device to an account from outside a terminal. It works on a
// Client of its own, because the device of c is spent once WhatsApp logged it out.
func (c *Client) Link(ctx context.Context, account messaging.Linking, show func(messaging.LinkStep) error) error {
	if account.Phone != "" && !phonePattern.MatchString(account.Phone) {
		return messaging.Refuse("Write the number with + and the code of the country, without spaces, such as +51999999999.")
	}

	fresh, err := c.reopen(ctx)
	if err != nil {
		return err
	}

	if fresh.wa.Store.ID != nil {
		// An earlier attempt got as far as storing the device, so the bot has one to
		// try. WhatsApp refuses it if that device never logged in.
		return nil
	}

	err = fresh.pair(ctx, account.Phone, show)

	switch {
	case errors.Is(err, ErrPairTimeout):
		return fmt.Errorf("%w: %w", messaging.Refuse("Nobody used the code in time. Ask for a new one."), err)
	case errors.Is(err, ErrPairFailed):
		return fmt.Errorf("%w: %w", messaging.Refuse("WhatsApp did not link the account. Wait a minute and try again."), err)
	default:
		return err
	}
}
