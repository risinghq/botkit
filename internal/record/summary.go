package record

import (
	"cmp"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Lines of the log that the report counts. Every bot writes them with these words.
const (
	lineUnanswered = "left a message for the bot unanswered"
	lineAsked      = "asked the model"

	// reasonStopped is the reason of a message that the bot left because it stopped.
	reasonStopped = "session_ended"

	levelError = "ERROR"
)

// stillWorking is how long a message may go without an end before it counts as lost.
const stillWorking = 10 * time.Minute

// lossNoticed is how long a connection may be dead before the bot says it lost it.
// WhatsApp takes three minutes of unanswered pings.
const lossNoticed = 4 * time.Minute

var anyNumber = regexp.MustCompile(`\d+`)

// entry is a row of the record.
type entry struct {
	at      time.Time
	version string
	level   string
	name    string
	message string
	attrs   map[string]any
}

func (e *entry) text(key string) string {
	text, _ := e.attrs[key].(string) //nolint:errcheck // another kind of value is no text.

	return text
}

// number reads an attribute that is a number, or a text that shows one.
func (e *entry) number(key string) float64 {
	if number, ok := e.attrs[key].(float64); ok {
		return number
	}

	number, err := strconv.ParseFloat(e.text(key), 64)
	if err != nil {
		return 0
	}

	return number
}

// tally counts what a build of the bot did.
type tally struct {
	version  string
	accepted int
	done     int
	failed   int
	// waits are the times from taking a message to being done with it, sorted.
	waits    []time.Duration
	asked    int
	noAnswer int
	dollars  float64
	searches int
}

// percentile is the wait that share of the messages stayed within.
func (t *tally) percentile(share float64) time.Duration {
	if len(t.waits) == 0 {
		return 0
	}

	return t.waits[int(share*float64(len(t.waits)-1))]
}

// name is the version, short enough for a table.
func (t *tally) name() string { return t.version[:min(len(t.version), longVersion)] }

// callCost is what a call of the model cost on average, in dollars.
func (t *tally) callCost() float64 { return t.dollars / float64(max(t.asked, 1)) }

// problem is a warning or an error, with how often it came.
type problem struct {
	level string
	name  string
	// detail is the error of the last one.
	detail string
	count  int
	last   time.Time
}

func (p *problem) String() string {
	if p.detail == "" {
		return p.name
	}

	return p.name + ": " + strings.ReplaceAll(p.detail, "\n", "; ")
}

// lostMessage is a message that the bot took and never finished.
type lostMessage struct {
	at      time.Time
	message string
}

type summary struct {
	from, to time.Time
	// isEmpty is a record without entries, and isCut one that begins after the
	// period does.
	isEmpty, isCut bool

	total    tally
	versions []*tally
	starts   int
	crashes  int
	// isOnline is whether the bot is connected at the end.
	isOnline bool
	// offlineSince is when it last lost the connection, or the start of the period.
	offlineSince time.Time
	offline      time.Duration
	lastStart    time.Time
	// unanswered counts the messages that the bot left on purpose, by reason.
	unanswered map[string]int
	lost       []lostMessage
	working    int
	problems   []*problem
	// errors counts the errors that did not come from a lost connection.
	errors int
	// failedInARow counts the answers that failed since the last that did not, without
	// those that a lost connection explains.
	failedInARow int
}

// outage is a time without a connection that the bot had before.
type outage struct{ from, to time.Time }

// explains is whether an error at that time comes from the outage. The end is not part
// of it, because a bot that stops on its own ends the outage with its last error.
func (o outage) explains(at time.Time) bool {
	return !at.Before(o.from.Add(-lossNoticed)) && at.Before(o.to)
}

// reader goes through the entries in order.
type reader struct {
	summary

	// lostAt is when the outage that lasts began, or zero.
	lostAt   time.Time
	outages  []outage
	errorsAt []time.Time
	// failedAt are the answers that failed since the last that did not.
	failedAt []time.Time

	// state is the last event about the connection.
	state string
	taken map[string]entry
	left  map[string]bool
}

// summarize works out what happened in a period. before is the last event about
// the connection before that, or empty.
func summarize(entries []entry, before string, from, to time.Time) summary {
	read := reader{
		summary: summary{from: from, to: to, offlineSince: from, unanswered: make(map[string]int)},
		state:   before, taken: make(map[string]entry), left: make(map[string]bool),
	}

	if before == eventDisconnected {
		read.lostAt = from
	}

	for index := range entries {
		read.add(&entries[index])
	}

	return read.finish()
}

func (r *reader) add(line *entry) {
	switch line.level {
	case levelEvent:
		r.event(line)
	case "WARN", levelError:
		r.problem(line)
	default:
		r.line(line)
	}
}

func (r *reader) event(event *entry) {
	switch event.name {
	case eventAccepted:
		r.taken[event.message] = *event
		r.both(event.version, func(t *tally) { t.accepted++ })
	case eventHandled:
		r.handled(event)
	default:
		r.connection(event)
	}
}

func (r *reader) connection(event *entry) {
	if event.name == eventStarted {
		r.starts++
		r.lastStart = event.at

		if r.state != "" && r.state != eventStopped {
			r.crashes++
		}
	}

	if event.name == eventStopped && event.text("error") != "" {
		failure := *event
		failure.level, failure.name = levelError, "the bot stopped on its own"
		r.problem(&failure)
	}

	wasOnline := r.state == eventConnected
	r.state = event.name

	switch isOnline := event.name == eventConnected; {
	case wasOnline && !isOnline:
		r.offlineSince = event.at
	case !wasOnline && isOnline:
		r.offline += event.at.Sub(r.offlineSince)
	}

	r.markOutage(event, wasOnline)
}

// markOutage begins or ends an outage with the event.
func (r *reader) markOutage(event *entry, wasOnline bool) {
	isLost := event.name == eventDisconnected

	switch {
	case wasOnline && isLost:
		r.lostAt = event.at
	case !isLost && !r.lostAt.IsZero():
		r.endOutage(event.at)
	}
}

func (r *reader) endOutage(at time.Time) {
	r.outages = append(r.outages, outage{from: r.lostAt, to: at})
	r.lostAt = time.Time{}
}

// unexplained counts the failures that no outage explains.
func (r *reader) unexplained(failures []time.Time) int {
	count := 0

	for _, at := range failures {
		if !slices.ContainsFunc(r.outages, func(o outage) bool { return o.explains(at) }) {
			count++
		}
	}

	return count
}

func (r *reader) handled(event *entry) {
	accepted, isKnown := r.taken[event.message]
	delete(r.taken, event.message)

	if r.left[event.message] {
		return
	}

	hasFailed := event.text("error") != ""
	if hasFailed {
		r.failedAt = append(r.failedAt, event.at)
	} else {
		r.failedAt = nil
	}

	r.both(event.version, func(count *tally) {
		if hasFailed {
			count.failed++
		} else {
			count.done++
		}

		if isKnown {
			count.waits = append(count.waits, event.at.Sub(accepted.at))
		}
	})
}

func (r *reader) line(line *entry) {
	switch line.name {
	case lineUnanswered:
		reason := cmp.Or(line.text("reason"), "unknown")
		if _, isTaken := r.taken[line.message]; isTaken && reason == reasonStopped {
			return
		}

		r.left[line.message] = true
		r.unanswered[reason]++
	case lineAsked:
		r.both(line.version, func(count *tally) {
			count.asked++
			count.dollars += line.number("dollars")
			count.searches += int(line.number("searches"))

			if line.attrs["answered"] == false {
				count.noAnswer++
			}
		})
	}
}

// problem adds line to those that differ from it only in their numbers.
func (r *reader) problem(line *entry) {
	name := anyNumber.ReplaceAllString(line.name, "N")

	index := slices.IndexFunc(r.problems, func(p *problem) bool { return p.level == line.level && p.name == name })
	if index < 0 {
		index = len(r.problems)
		r.problems = append(r.problems, &problem{level: line.level, name: name})
	}

	same := r.problems[index]
	same.count++
	same.last, same.detail = line.at, line.text("error")

	if line.level == levelError {
		r.errorsAt = append(r.errorsAt, line.at)
	}
}

// both counts for everything and for the build version.
func (r *reader) both(version string, count func(*tally)) {
	index := slices.IndexFunc(r.versions, func(t *tally) bool { return t.version == version })
	if index < 0 {
		index = len(r.versions)
		r.versions = append(r.versions, &tally{version: version})
	}

	count(r.versions[index])
	count(&r.total)
}

func (r *reader) finish() summary {
	r.isOnline = r.state == eventConnected
	if !r.isOnline {
		r.offline += r.to.Sub(r.offlineSince)
	}

	if !r.lostAt.IsZero() {
		r.endOutage(r.to)
	}

	r.errors = r.unexplained(r.errorsAt)
	r.failedInARow = r.unexplained(r.failedAt)

	for _, message := range slices.Sorted(maps.Keys(r.taken)) {
		took := r.taken[message].at

		switch {
		case r.left[message]:
		case took.After(r.lastStart) && r.to.Sub(took) < stillWorking:
			r.working++
		default:
			r.lost = append(r.lost, lostMessage{at: took, message: message})
		}
	}

	slices.SortStableFunc(r.lost, func(a, b lostMessage) int { return a.at.Compare(b.at) })
	slices.SortStableFunc(r.problems, func(a, b *problem) int {
		return cmp.Or(cmp.Compare(a.level, b.level), cmp.Compare(b.count, a.count))
	})

	slices.Sort(r.total.waits)

	for _, version := range r.versions {
		slices.Sort(version.waits)
	}

	return r.summary
}
