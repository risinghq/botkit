package fake

import (
	"context"
	"fmt"

	"github.com/risinghq/botkit/messaging"
)

// PairingCode is what Link asks to type for an account given by its number.
const PairingCode = "KITB-OTKT"

var _ messaging.Linker = (*Client)(nil)

// Link shows one code and waits until AcceptLink.
func (c *Client) Link(ctx context.Context, account messaging.Linking, show func(messaging.LinkStep) error) error {
	step := messaging.LinkStep{Scan: "fake"}
	if account.Phone != "" {
		step = messaging.LinkStep{Type: PairingCode}
	}

	err := show(step)
	if err != nil {
		return err
	}

	select {
	case <-ctx.Done():
		return fmt.Errorf("link: %w", ctx.Err())
	case <-c.accepted:
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.paired = true

	return nil
}

// AcceptLink is the phone that lets the bot in, now or once a Link asks.
func (c *Client) AcceptLink() { c.accepted <- struct{}{} }
