package whatsapp

import (
	"sync"

	"go.mau.fi/whatsmeow/types/events"
)

// gate decides whether the bot takes a message or leaves it with WhatsApp.
type gate struct {
	// mu is held while a message goes through, so that a closed gate means that
	// none is on its way.
	mu     sync.Mutex
	closed bool
}

func (g *gate) open() {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.closed = false
}

func (g *gate) close() {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.closed = true
}

// pass gives evt to receive, unless it is a message and the gate is closed. It
// reports whether receive had it. When it did not, whatsmeow sends no receipt.
func (g *gate) pass(evt any, receive func(any)) bool {
	if _, isMessage := evt.(*events.Message); !isMessage {
		receive(evt)

		return true
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	if g.closed {
		return false
	}

	receive(evt)

	return true
}

// HoldMessages implements messaging.Holder.
func (c *Client) HoldMessages() { c.gate.close() }
