package azumi

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/risinghq/botkit/messaging"
)

const (
	signDone    = "✅"
	signFailed  = "⚠️"
	signWait    = "⏳"
	signSpent   = "😴"
	signWorking = "👀"

	// patience is how long an answer takes before the bot shows that it is at work.
	patience = 4 * time.Second
)

// signal tells the author something with an emoji on their message, which bothers
// nobody else in a busy group. Where the service refuses the emoji, it says text.
func signal(ctx context.Context, chat *messaging.Chat, emoji, text string) error {
	if chat.React(ctx, emoji) == nil {
		return nil
	}

	_, err := chat.Notify(ctx, text)

	return err
}

// working is the emoji on a message whose answer takes long. The bot has one
// reaction on a message, so one that the model chooses replaces it for good.
type working struct {
	chat *messaging.Chat
	log  *slog.Logger

	mu              sync.Mutex
	isShown, isOver bool
}

type workingKey struct{}

// showWorking puts the emoji on the message of chat after some time. The caller
// calls stop, which takes it off.
func showWorking(ctx context.Context, chat *messaging.Chat, after time.Duration, log *slog.Logger) (answering context.Context, stop func()) {
	work := &working{chat: chat, log: log}
	timer := time.AfterFunc(after, func() { work.show(ctx) })

	return context.WithValue(ctx, workingKey{}, work), func() {
		timer.Stop()
		work.stop(ctx)
	}
}

func (w *working) show(ctx context.Context) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.isOver {
		return
	}

	err := w.chat.React(ctx, signWorking)
	if err != nil {
		w.log.WarnContext(ctx, "could not show that an answer takes long", "error", err)

		return
	}

	w.isShown = true
}

func (w *working) stop(ctx context.Context) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.isOver {
		return
	}

	w.isOver = true

	if !w.isShown {
		return
	}

	// A stopping bot must not leave it on the message.
	clearing, cancel := context.WithTimeout(context.WithoutCancel(ctx), saveTimeout)
	defer cancel()

	err := w.chat.React(clearing, "")
	if err != nil {
		w.log.WarnContext(ctx, "could not take a reaction back", "error", err)
	}
}

// insteadOfWorking sets a reaction on the message that ctx answers, which then stays.
func insteadOfWorking(ctx context.Context, set func() error) error {
	work, isWorking := ctx.Value(workingKey{}).(*working)
	if !isWorking {
		return set()
	}

	work.mu.Lock()
	defer work.mu.Unlock()

	err := set()
	if err == nil {
		work.isOver = true
	}

	return err
}
