package record

import (
	"context"
	"log/slog"
	"maps"
	"regexp"
	"slices"
)

// longestText bounds one attribute, such as the stack of a panic.
const longestText = 4000

// phoneNumber matches what may be the number of a person, which the libraries of the
// platforms write in their lines.
var phoneNumber = regexp.MustCompile(`\d{8,}`)

// Handler passes every line on to next, and keeps those of level Info and above.
func (b *Book) Handler(next slog.Handler) slog.Handler {
	return handler{book: b, next: next}
}

type handler struct {
	book *Book
	next slog.Handler
	// group is the prefix of the attributes to come, and with holds those that every
	// line has.
	group string
	with  facts
}

func (h handler) Enabled(ctx context.Context, level slog.Level) bool {
	return level >= slog.LevelInfo || h.next.Enabled(ctx, level)
}

func (h handler) Handle(ctx context.Context, line slog.Record) error {
	if line.Level >= slog.LevelInfo {
		about := factsOf(ctx)
		if h.with.message != "" {
			about.message = h.with.message
		}

		about.rest = maps.Clone(h.with.rest)

		line.Attrs(func(attr slog.Attr) bool {
			about.add(h.group, attr)

			return true
		})

		h.book.add(line.Time, line.Level.String(), withoutNumbers(line.Message), about)
	}

	if !h.next.Enabled(ctx, line.Level) {
		return nil
	}

	return h.next.Handle(ctx, line) //nolint:wrapcheck // the handler adds nothing to what next says.
}

func (h handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	h.next = h.next.WithAttrs(attrs)
	h.with.rest = maps.Clone(h.with.rest)

	for _, attr := range attrs {
		h.with.add(h.group, attr)
	}

	return h
}

func (h handler) WithGroup(name string) slog.Handler {
	h.next = h.next.WithGroup(name)
	if name != "" {
		h.group += name + "."
	}

	return h
}

// add takes attr, whose name follows the prefix group. Who wrote a message and
// where stay out.
func (f *facts) add(group string, attr slog.Attr) {
	value := attr.Value.Resolve()

	if value.Kind() == slog.KindGroup {
		for _, inner := range value.Group() {
			f.add(group+attr.Key+".", inner)
		}

		return
	}

	switch key := group + attr.Key; key {
	case "id":
		f.message = value.String()
	case "chat", "community", "user", "":
	default:
		if f.rest == nil {
			f.rest = make(map[string]any)
		}

		f.rest[key] = plain(value)
	}
}

// plain is value as JSON holds it.
func plain(value slog.Value) any {
	if slices.Contains([]slog.Kind{slog.KindBool, slog.KindInt64, slog.KindUint64, slog.KindFloat64}, value.Kind()) {
		return value.Any()
	}

	text := []rune(withoutNumbers(value.String()))

	return string(text[:min(len(text), longestText)])
}

func withoutNumbers(text string) string { return phoneNumber.ReplaceAllString(text, "<number>") }
