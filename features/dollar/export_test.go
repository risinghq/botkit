package dollar

import (
	"context"

	"github.com/risinghq/botkit/module"
)

// From is New with the addresses of the two sources.
func From(official, houses string) module.New {
	return func(_ context.Context, host module.Host) (module.Module, error) {
		return from(official, houses, host.Log), nil
	}
}
