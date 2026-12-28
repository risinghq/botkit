package bot

import (
	"sync"
	"time"

	"github.com/risinghq/botkit/messaging"
)

const (
	// lateEdit is how old a message may be when an edit makes it one for the bot.
	lateEdit = 15 * time.Minute
	// maxUnwanted bounds the messages the bot remembers for that.
	maxUnwanted = 1000
)

// written names a message and its author. A service may let someone send an edit
// that names the message of another person.
type written struct {
	chat, user messaging.Address
	id         string
}

func writtenAs(msg messaging.Message) written {
	return written{chat: msg.Chat, user: msg.User, id: msg.ID}
}

// unwanted remembers the last messages the app did not want, so that an edit can
// turn one into a message for the bot. It is safe for concurrent use.
type unwanted struct {
	mu    sync.Mutex
	times map[written]time.Time
	// order holds the keys of times and those already taken, oldest first.
	order []written
}

func (u *unwanted) add(msg messaging.Message) {
	u.mu.Lock()
	defer u.mu.Unlock()

	if len(u.order) == maxUnwanted {
		delete(u.times, u.order[0])
		u.order = u.order[1:]
	}

	key := writtenAs(msg)
	u.times[key] = msg.Time
	u.order = append(u.order, key)
}

// take reports whether edit changes a message that u remembers and is recent, and
// forgets the message, so that the bot answers it once.
func (u *unwanted) take(edit messaging.Message) bool {
	u.mu.Lock()
	defer u.mu.Unlock()

	key := writtenAs(edit)
	sent, known := u.times[key]
	delete(u.times, key)

	return known && edit.Time.Sub(sent) <= lateEdit
}

// revise serves msg, the new version of a message, when only the edit made it one
// for the bot, such as by adding the mention.
func (b *Bot) revise(msg messaging.Message) {
	if b.wants(msg) && b.unwanted.take(msg) {
		b.serve(msg)

		return
	}

	b.endWork()
}
