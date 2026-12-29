package bot

import "time"

const (
	RefusalSlots = refusalSlots
	MaxWaiting   = maxWaiting
)

// SetFinish shortens how long Run lets the bot finish its answers.
func (b *Bot) SetFinish(d time.Duration) { b.finish = d }

// SetGrace shortens how long Run waits for handlers after a stop.
func (b *Bot) SetGrace(d time.Duration) { b.grace = d }
