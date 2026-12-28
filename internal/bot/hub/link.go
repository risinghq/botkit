package hub

import (
	"context"
	"fmt"

	"github.com/risinghq/botkit/messaging"
)

var _ messaging.Linker = (*Hub)(nil)

// Link asks the platform that has the service of the account.
func (h *Hub) Link(ctx context.Context, account messaging.Linking, show func(messaging.LinkStep) error) error {
	for _, each := range h.links {
		linker, ok := each.Transport.(messaging.Linker)
		if !ok || each.Name != account.Service {
			continue
		}

		err := linker.Link(ctx, account, show)
		if err != nil {
			return fmt.Errorf("%s: %w", each.Name, err)
		}

		return nil
	}

	return messaging.Refuse("The bot cannot link an account on %s.", account.Service)
}
