package whatsapp

import (
	"fmt"
	"regexp"
)

// stanza matches the text of a whole WhatsApp message as whatsmeow prints it.
var stanza = regexp.MustCompile(`^<([a-z][\w:-]*)[\s/>]`)

// withoutStanzas is args with only the tag of each whole message, because the rest
// holds the name of its sender.
func withoutStanzas(args []any) []any {
	brief := make([]any, len(args))

	for index, arg := range args {
		brief[index] = arg

		found := stanza.FindStringSubmatch(fmt.Sprint(arg))
		if found != nil {
			brief[index] = "<" + found[1] + ">"
		}
	}

	return brief
}
