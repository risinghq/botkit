package bot

import (
	"context"
	"slices"
	"time"

	"github.com/risinghq/botkit/messaging"
)

// retryPause is how long the bot waits before it looks again whether the service of
// an unfinished message is connected.
const retryPause = time.Second

// Inbox keeps each message that the bot takes until the bot is done with it. What a
// crash left there is taken up at the next start.
type Inbox interface {
	// Keep saves msg and returns what Done and Retry call it.
	Keep(ctx context.Context, msg messaging.Message) (int64, error)
	Done(ctx context.Context, id int64) error
	// Left returns the messages of earlier runs, oldest first.
	Left(ctx context.Context) ([]Kept, error)
	// Retry notes that the bot begins with a message of Left. Left does not return
	// it again.
	Retry(ctx context.Context, id int64) error
}

// Kept is a message in an Inbox.
type Kept struct {
	// ID is 0 for a message that is in no Inbox.
	ID      int64
	Message messaging.Message
}

// keep saves msg before the service hears that the bot has it. It leaves out a
// pressed button: some answers to one are only for the person who pressed it, and
// after a restart they would come out for everyone.
func (b *Bot) keep(msg messaging.Message) Kept {
	kept := Kept{Message: msg}
	if b.opts.Inbox == nil || msg.Pressed {
		return kept
	}

	id, err := b.opts.Inbox.Keep(b.ctx, msg)
	if err != nil {
		b.log.ErrorContext(b.ctx, "could not keep a message; a crash would lose it", "id", msg.ID, "error", err)
	}

	kept.ID = id

	return kept
}

func (b *Bot) finished(ctx context.Context, kept Kept) {
	if kept.ID == 0 {
		return
	}

	err := b.opts.Inbox.Done(context.WithoutCancel(ctx), kept.ID)
	if err != nil {
		b.log.ErrorContext(ctx, "could not forget a finished message", "id", kept.Message.ID, "error", err)
	}
}

// readInbox returns what earlier runs left. It runs before the bot connects.
func (b *Bot) readInbox(ctx context.Context) []Kept {
	if b.opts.Inbox == nil {
		return nil
	}

	left, err := b.opts.Inbox.Left(ctx)
	if err != nil {
		b.log.ErrorContext(ctx, "could not read the unfinished messages", "error", err)

		return nil
	}

	for index := range left {
		b.left[writtenAs(left[index].Message)] = true
	}

	return left
}

// isLeft reports whether msg waits in the inbox since an earlier run. The service
// delivers it once more when the crash came before the receipt.
func (b *Bot) isLeft(msg messaging.Message) bool {
	return !msg.Pressed && b.left[writtenAs(msg)]
}

// takeUp deals with what earlier runs left, one message at a time. If one of them
// crashes the bot, those after it are still untried. It starts no message once
// stopping is done; the next run takes those up.
func (b *Bot) takeUp(ctx, stopping context.Context, left []Kept) {
	waiting, end := context.WithCancel(ctx)
	defer end()

	defer context.AfterFunc(stopping, end)()

	for len(left) > 0 && waiting.Err() == nil {
		next := b.reachable(left)
		if next < 0 {
			select {
			case <-waiting.Done():
			case <-time.After(retryPause):
			}

			continue
		}

		select {
		case b.slots <- struct{}{}:
		case <-waiting.Done():
			return
		}

		b.beginWork()
		b.retry(ctx, left[next])

		left = slices.Delete(left, next, next+1)
	}
}

func (b *Bot) retry(ctx context.Context, kept Kept) {
	current := b.taken(b.slots)
	defer current.pause()

	msg := kept.Message
	if b.filter(msg) != "" {
		// The operator took the bot out of the chat in the meantime.
		b.finished(ctx, kept)

		return
	}

	err := b.opts.Inbox.Retry(ctx, kept.ID)
	if err != nil {
		b.log.ErrorContext(ctx, "could not take up an unfinished message", "id", msg.ID, "error", err)

		return
	}

	b.log.InfoContext(ctx, "taking up a message that the last run did not finish", "id", msg.ID)
	b.handle(context.WithValue(ctx, turnKey{}, current), b.chat(msg), kept)
}

// reachable is the first message whose service is connected, or -1.
func (b *Bot) reachable(left []Kept) int {
	for index := range left {
		service, err := messaging.ServiceFor(b.client, left[index].Message.Chat)
		if err == nil && isConnected(service) {
			return index
		}
	}

	return -1
}

// isConnected trusts a service that does not report its accounts.
func isConnected(service messaging.Transport) bool {
	accounts := messaging.Accounts(service)
	for _, account := range accounts {
		if account.Connected {
			return true
		}
	}

	return len(accounts) == 0
}
