package whatsapp

import (
	"slices"
	"sync"

	"go.mau.fi/whatsmeow/types/events"

	"github.com/risinghq/botkit/messaging"
)

// groupList keeps the groups of the account as the operator sees them, because
// WhatsApp takes a second to list them and limits how often an account asks.
type groupList struct {
	mu     sync.Mutex
	kept   []messaging.Entity
	isKept bool
	// changes counts what made the list outdated, so that a list read before a
	// change is not kept after it.
	changes int
}

func (l *groupList) follow(evt any) {
	switch evt.(type) {
	case *events.Connected, *events.JoinedGroup, *events.GroupInfo:
		l.outdate()
	}
}

func (l *groupList) outdate() {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.kept, l.isKept = nil, false
	l.changes++
}

// read returns the kept list, or false when it must be read again. changes goes to keep.
func (l *groupList) read() (groups []messaging.Entity, isKept bool, changes int) {
	l.mu.Lock()
	defer l.mu.Unlock()

	return slices.Clone(l.kept), l.isKept, l.changes
}

func (l *groupList) keep(groups []messaging.Entity, changes int) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if changes == l.changes {
		l.kept, l.isKept = slices.Clone(groups), true
	}
}
