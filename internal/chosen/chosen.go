// Package chosen lets the operator choose on the website the groups where the
// bot works, instead of listing their addresses in a setting.
package chosen

import (
	"context"
	"database/sql"
	"sync"

	"github.com/risinghq/botkit/internal/chosen/internal/tables"
	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

// Chats are the chosen groups. There are none until New has read them.
type Chats struct {
	store store

	mu sync.RWMutex
	on map[messaging.Address]bool
}

// New is a module.New. Without this module there is nowhere to choose, so it has
// no switch.
func (c *Chats) New(ctx context.Context, host module.Host) (module.Module, error) {
	opened, err := openStore(ctx, host.Database)
	if err != nil {
		return module.Module{}, err
	}

	kept, err := opened.all(ctx)
	if err != nil {
		return module.Module{}, err
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.store, c.on = opened, make(map[messaging.Address]bool, len(kept))
	for _, chat := range kept {
		c.on[chat] = true
	}

	return module.Module{
		Name:     "chats",
		About:    "The bot works only in the groups that you choose here.",
		Fixed:    true,
		OnDelete: c.forget,
		Page:     c.page(),
	}, nil
}

// Has reports whether the bot works in chat.
func (c *Chats) Has(chat messaging.Address) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.on[chat]
}

func (c *Chats) set(ctx context.Context, chat messaging.Address, isOn bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	save := c.store.drop
	if isOn {
		save = c.store.choose
	}

	err := save(ctx, chat)
	if err != nil {
		return err
	}

	c.on[chat] = isOn

	return nil
}

// forget is the OnDelete of the module. If the change is undone, the bot stays
// out of the group until it restarts, which is the safe side.
func (c *Chats) forget(ctx context.Context, change *sql.Tx, place messaging.Address) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.on, place)

	return store{queries: tables.New(change)}.drop(ctx, place)
}
