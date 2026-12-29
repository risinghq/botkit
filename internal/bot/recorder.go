package bot

import (
	"context"
	"log/slog"
)

// Recorder receives the runtime's events by name, for metrics or tracing.
// Record is called from many goroutines and must not block.
//
// The names are message_received, message_dropped (reason), message_accepted (it
// goes to Handle, perhaps after a wait), message_handled (duration, error when
// Handle failed), connected, disconnected and session_ended (reason, detail).
// Message events also carry id, chat and user, and community in a group.
type Recorder interface {
	Record(ctx context.Context, name string, attrs ...slog.Attr)
}

type messageKey struct{}

// MessageIn returns the ID of the message that a handler with ctx deals with, or
// nothing.
func MessageIn(ctx context.Context) string {
	id, _ := ctx.Value(messageKey{}).(string) //nolint:errcheck // other work deals with no message.

	return id
}

// logRecorder writes each event to the log at debug level.
type logRecorder struct {
	log *slog.Logger
}

func (r logRecorder) Record(ctx context.Context, name string, attrs ...slog.Attr) {
	r.log.LogAttrs(ctx, slog.LevelDebug, name, attrs...)
}
