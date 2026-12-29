package whatsapp_test

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	waBinary "go.mau.fi/whatsmeow/binary"

	"github.com/risinghq/botkit/whatsapp"
)

func TestTheLogNamesNoSender(t *testing.T) {
	t.Parallel()

	node := waBinary.Node{Tag: "message", Attrs: waBinary.Attrs{"notify": "Lucía", "type": "text"}}

	for name, arg := range map[string]any{"as a node": node, "as a pointer": &node, "as text": node.String()} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var buf bytes.Buffer

			log := whatsapp.NewLogger(slog.New(slog.NewTextHandler(&buf, nil)), "Client")
			log.Warnf("handling took %d s for %s", 7, arg)

			if got := buf.String(); !strings.Contains(got, `msg="handling took 7 s for <message>"`) {
				t.Errorf("the log says %q, want only the tag of the message", got)
			}
		})
	}
}
