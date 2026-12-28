// Package linking lets the operator link the bot to an account from the website:
// it runs one attempt at a time and keeps what the operator has to do next.
package linking

import (
	"cmp"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"rsc.io/qr"

	"github.com/risinghq/botkit/messaging"
)

// Phase is how far an attempt is.
type Phase string

const (
	// Idle means that there was no attempt.
	Idle Phase = "idle"
	// Asking means that the service has not given a code yet.
	Asking Phase = "asking"
	// Waiting means that the operator has to use the code.
	Waiting Phase = "waiting"
	// Accepted means that the phone let the bot in, which now logs in.
	Accepted Phase = "accepted"
	// Linked means that the bot has the account and starts again with it.
	Linked Phase = "linked"
	Failed Phase = "failed"
)

// State is what the website shows of an attempt.
type State struct {
	Phase   Phase  `json:"phase"`
	Service string `json:"service,omitempty"`
	// Picture is the QR code to scan, as the address of an image.
	Picture string `json:"picture,omitempty"`
	// Code is what to type on the phone.
	Code string `json:"code,omitempty"`
	// Why says what went wrong.
	Why string `json:"why,omitempty"`
}

// Desk runs the attempts to link an account.
type Desk struct {
	ctx       context.Context //nolint:containedctx // an attempt outlives the request that starts it.
	transport messaging.Transport
	restart   func()
	log       *slog.Logger

	// turn is held while an attempt is replaced, so that two never run.
	turn     sync.Mutex
	attempts sync.WaitGroup

	mu    sync.Mutex
	state State
	// remedy is what ended the session of the bot, or empty while it has one.
	remedy string
	// stop ends the attempt that runs. It is nil when none does.
	stop context.CancelFunc
	// attempt counts them, so that one that was stopped changes nothing anymore.
	attempt int
}

// New returns a Desk whose attempts end with ctx. The bot uses a new account only
// after restart, which the Desk calls once it has linked one.
func New(ctx context.Context, transport messaging.Transport, restart func(), log *slog.Logger) *Desk {
	return &Desk{ctx: ctx, transport: transport, restart: restart, log: log, state: State{Phase: Idle}}
}

// State returns how the last attempt is going.
func (d *Desk) State() State {
	d.mu.Lock()
	defer d.mu.Unlock()

	return d.state
}

// End tells the Desk that the bot has stopped until the operator acts.
func (d *Desk) End(end *messaging.SessionEndedError) {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.remedy = end.Remedy
}

// Accounts are those of the bot. One that ended with the session says why, also
// when its service does not.
func (d *Desk) Accounts() []messaging.Account {
	accounts := messaging.Accounts(d.transport)

	d.mu.Lock()
	defer d.mu.Unlock()

	if d.remedy == "" {
		return accounts
	}

	for index := range accounts {
		accounts[index].Connected = false
		accounts[index].Remedy = cmp.Or(accounts[index].Remedy, d.remedy)
	}

	return accounts
}

// Restart makes the bot connect again, after the operator has solved what ended
// its session.
func (d *Desk) Restart() { d.restart() }

// Start begins an attempt, which replaces the one that runs.
func (d *Desk) Start(account messaging.Linking) (State, error) {
	linker, ok := d.transport.(messaging.Linker)
	if !ok || !d.isLinkable(account.Service) {
		return State{}, messaging.Refuse("The bot already has an account there, or cannot link one from here.")
	}

	d.turn.Lock()
	defer d.turn.Unlock()

	d.cancel()

	d.mu.Lock()
	defer d.mu.Unlock()

	ctx, stop := context.WithCancel(d.ctx)
	d.attempt++
	d.stop = stop
	d.state = State{Phase: Asking, Service: account.Service}

	attempt := d.attempt

	d.attempts.Go(func() {
		defer stop()

		err := linker.Link(ctx, account, func(step messaging.LinkStep) error { return d.show(attempt, step) })
		d.finish(ctx, attempt, err)
	})

	return d.state, nil
}

// Cancel ends the attempt that runs, if one does.
func (d *Desk) Cancel() {
	d.turn.Lock()
	defer d.turn.Unlock()

	d.cancel()
}

// Wait returns once no attempt runs. The context of New must have ended.
func (d *Desk) Wait() { d.attempts.Wait() }

func (d *Desk) cancel() {
	d.mu.Lock()

	if d.stop != nil {
		d.stop()
		d.stop = nil
	}

	d.attempt++
	d.state = State{Phase: Idle}
	d.mu.Unlock()

	// A service may refuse a second attempt while the first one is still leaving.
	d.attempts.Wait()
}

func (d *Desk) isLinkable(service string) bool {
	for _, account := range messaging.Accounts(d.transport) {
		if account.Service == service && account.Linkable {
			return true
		}
	}

	return false
}

func (d *Desk) show(attempt int, step messaging.LinkStep) error {
	next := State{Phase: Waiting, Code: step.Type}

	switch {
	case step.Accepted:
		next.Phase = Accepted
	case step.Scan != "":
		picture, err := draw(step.Scan)
		if err != nil {
			return err
		}

		next.Picture = picture
	}

	d.set(attempt, next)

	return nil
}

func (d *Desk) finish(ctx context.Context, attempt int, err error) {
	if err == nil {
		d.set(attempt, State{Phase: Linked})
		d.restart()

		return
	}

	if ctx.Err() != nil {
		return
	}

	why := "The bot could not link the account. Its log has the reason."
	if refusal, refused := errors.AsType[*messaging.RefusalError](err); refused {
		why = refusal.Text
	}

	d.log.WarnContext(ctx, "no account linked", "error", err)
	d.set(attempt, State{Phase: Failed, Why: why})
}

// set changes the state, unless attempt is over.
func (d *Desk) set(attempt int, next State) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if attempt != d.attempt {
		return
	}

	next.Service = d.state.Service
	d.state = next
}

// draw returns a QR code as the address of an image.
func draw(content string) (string, error) {
	code, err := qr.Encode(content, qr.L)
	if err != nil {
		return "", fmt.Errorf("draw the code: %w", err)
	}

	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(code.PNG()), nil
}
