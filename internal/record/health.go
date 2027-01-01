package record

import (
	"context"
	"time"
)

// Health is what an alert needs to know about a period.
type Health struct {
	IsOnline bool
	// Offline is how long the run at the end of the period has lacked a connection.
	Offline time.Duration
	// FailedInARow is how many answers failed since the last that did not.
	FailedInARow int
	// Troubles are sentences about what failed, worst first.
	Troubles []string
}

// Health reads how the bot did from one time to another.
func (b *Book) Health(ctx context.Context, from, until time.Time) (Health, error) {
	found, err := load(ctx, b.queries, from, until)
	if err != nil {
		return Health{}, err
	}

	health := Health{IsOnline: found.isOnline, FailedInARow: found.failedInARow}

	if !found.isOnline {
		since := found.offlineSince
		if found.lastStart.After(since) {
			since = found.lastStart
		}

		health.Offline = until.Sub(since)
	}

	// A run that has just begun still takes up what the last one left.
	if until.Sub(found.lastStart) < stillWorking {
		found.lost = nil
	}

	for _, trouble := range troubles(found) {
		health.Troubles = append(health.Troubles, trouble.what)
	}

	return health, nil
}
