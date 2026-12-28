package azumi

import (
	"context"
	"fmt"
	"time"

	"github.com/risinghq/botkit/ai"
	"github.com/risinghq/botkit/messaging"
)

const (
	callAnswer = "answer"
	callNotice = "notice"
	// callGroup counts the answers of a group, under the address of the group.
	callGroup = "group"

	// keepCalls is no shorter than the longest window of a limit.
	keepCalls = time.Hour

	groupPerMinute = 20

	spentToday = "I have used up what I may spend today. I answer again after midnight."
)

// limits keep one person or one group from taking all of the bot. They count over the
// last minute rather than by the clock, and those of a person across chats.
type limits struct {
	store      limitsStore
	supporters supportersStore
	usage      usage
	// perMinute is for those without a quota of their own, and forSupporters for the
	// supporters among them.
	perMinute, forSupporters int
	// perGroup is for all of a group together. 0 is no limit.
	perGroup int
	// perDay is what the bot spends on models before it answers nobody until midnight.
	// 0 is no limit.
	perDay ai.Dollars
}

// refused is a question that gets no answer.
type refused struct {
	emoji, text string
	// isFirst is set for the first in a minute, the only one whose author is told.
	isFirst bool
}

// counter is one limit that a question counts against.
type counter struct {
	of    messaging.Address
	kind  string
	limit int
	whose string
}

func (c counter) refusal(wait time.Duration) refused {
	seconds := max(int((wait+time.Second-1)/time.Second), 1)

	return refused{emoji: signWait, text: fmt.Sprintf("That is over %s limit of %s a minute. Try again in %s.",
		c.whose, counted(c.limit, "message"), counted(seconds, "second"))}
}

func counted(count int, what string) string {
	if count == 1 {
		return "1 " + what
	}

	return fmt.Sprintf("%d %ss", count, what)
}

// ask counts the question msg, or returns why it is over a limit.
func (l limits) ask(ctx context.Context, msg messaging.Message) (*refused, error) {
	limit, err := l.of(ctx, msg.User)
	if err != nil {
		return nil, err
	}

	counters := []counter{{of: msg.User, kind: callAnswer, limit: limit, whose: "your"}}
	if msg.Group && l.perGroup > 0 {
		counters = append(counters, counter{of: msg.Chat, kind: callGroup, limit: l.perGroup, whose: "the group's"})
	}

	for _, one := range counters {
		wait, err := l.spend(ctx, one.of, one.kind, msg.Time, one.limit, time.Minute)
		if err != nil {
			return nil, err
		}

		if wait > 0 {
			return l.refuse(ctx, msg, one.refusal(wait))
		}
	}

	return nil, nil //nolint:nilnil // no refusal and no failure.
}

// askMoney returns a refusal when the bot has spent what it may in a day.
func (l limits) askMoney(ctx context.Context, msg messaging.Message) (*refused, error) {
	isSpent, err := l.isSpent(ctx, msg.Time)
	if err != nil || !isSpent {
		return nil, err
	}

	return l.refuse(ctx, msg, refused{emoji: signSpent, text: spentToday})
}

func (l limits) isSpent(ctx context.Context, now time.Time) (bool, error) {
	if l.perDay == 0 {
		return false, nil
	}

	today, err := l.usage.store.between(ctx, midnight(now, l.usage.zone, 0), now)

	return today.Cost >= l.perDay, err
}

// refuse notes that the author of msg is told, which they are once a minute.
func (l limits) refuse(ctx context.Context, msg messaging.Message, why refused) (*refused, error) {
	told, err := l.spend(ctx, msg.User, callNotice, msg.Time, 1, time.Minute)
	why.isFirst = told == 0

	return &why, err
}

// of is how many questions a minute person may ask.
func (l limits) of(ctx context.Context, person messaging.Address) (int, error) {
	own, hasOwn, err := l.store.quotaOf(ctx, person)
	if err != nil {
		return 0, err
	}

	if hasOwn {
		return own.perMinute, nil
	}

	supporter, err := l.supporters.find(ctx, person)

	return l.usual(supporter != 0), err
}

// usual is the limit of someone without a quota.
func (l limits) usual(isSupporter bool) int {
	if isSupporter {
		return l.forSupporters
	}

	return l.perMinute
}

// spend counts a call and returns 0, or how long until person may make the next one
// when limit of them are in the window that ends now.
func (l limits) spend(
	ctx context.Context, person messaging.Address, kind string, now time.Time, limit int, window time.Duration,
) (time.Duration, error) {
	since := now.Add(-window)

	isCounted, err := l.store.spend(ctx, person, kind, now, since, limit)
	if err != nil || isCounted {
		return 0, err
	}

	// The next call fits once this one leaves the window.
	blocking, err := l.store.lastButOf(ctx, person, kind, since, limit-1)
	if err != nil {
		return 0, err
	}

	return max(blocking.Add(window).Sub(now), time.Millisecond), nil
}

func (l limits) prune(ctx context.Context, _ messaging.Transport, now time.Time) error {
	return l.store.deleteBefore(ctx, now.Add(-keepCalls))
}
