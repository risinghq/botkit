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
	mu     sync.Mutex
	firsts map[written]firstVersion
	// order holds the keys of firsts and those already taken, oldest first.
	order []written
}

// firstVersion is what an edit does not repeat. WhatsApp sends the new caption of a
// picture without what it takes to download the picture.
type firstVersion struct {
	sent  time.Time
	media *messaging.Media
}

func (u *unwanted) add(msg messaging.Message) {
	u.mu.Lock()
	defer u.mu.Unlock()

	if len(u.order) == maxUnwanted {
		delete(u.firsts, u.order[0])
		u.order = u.order[1:]
	}

	key := writtenAs(msg)
	u.firsts[key] = firstVersion{sent: msg.Time, media: msg.Media}
	u.order = append(u.order, key)
}

// take returns the first version of the message that edit changes, and reports
// whether u remembers it and it is recent. It forgets the message, so that the bot
// answers it once.
func (u *unwanted) take(edit messaging.Message) (firstVersion, bool) {
	u.mu.Lock()
	defer u.mu.Unlock()

	key := writtenAs(edit)
	first, known := u.firsts[key]
	delete(u.firsts, key)

	return first, known && edit.Time.Sub(first.sent) <= lateEdit
}

// revise serves msg, the new version of a message, when only the edit made it one
// for the bot, such as by adding the mention.
func (b *Bot) revise(msg messaging.Message) {
	if !b.wants(msg) {
		b.endWork()

		return
	}

	first, isRecent := b.unwanted.take(msg)
	if !isRecent {
		b.endWork()

		return
	}

	if first.media != nil {
		msg.Media = first.media
	}

	b.serve(msg)
}
