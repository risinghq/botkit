package azumi

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// withoutName is answer without the name of the person at its start, as in "Ana, yes".
// The answer is already a reply to them, and the model copies the habit from its own
// earlier answers. A capital after the comma may be the next name of a list.
func withoutName(answer, person string) string {
	first, rest, hasComma := strings.Cut(answer, ",")
	if !hasComma || !isNameOf(first, person) {
		return answer
	}

	rest = strings.TrimSpace(rest)

	start := strings.IndexFunc(rest, unicode.IsLetter)
	if start < 0 {
		return answer
	}

	letter, size := utf8.DecodeRuneInString(rest[start:])
	if unicode.IsUpper(letter) {
		return answer
	}

	return rest[:start] + string(unicode.ToUpper(letter)) + rest[start+size:]
}

// isNameOf reports whether called is the name that person shows in the chat or its
// first word, whatever signs and emoji they put around it.
func isNameOf(called, person string) bool {
	isSign := func(letter rune) bool { return !unicode.IsLetter(letter) }
	words := strings.FieldsFunc(person, isSign)
	called = strings.TrimSpace(called)

	return len(words) > 0 && (strings.EqualFold(called, words[0]) || strings.EqualFold(called, strings.Join(words, " ")))
}
