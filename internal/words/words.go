// Package words finds words in text the way people search: without accents, in any
// case, and also as the start of a longer word.
package words

import (
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// In returns the words of text without accents, in lower case, each once. A
// single letter is no word, but a digit is.
func In(text string) []string {
	var words []string

	for _, word := range split(text) {
		if (len(word) > 1 || unicode.IsDigit(rune(word[0]))) && !slices.Contains(words, word) {
			words = append(words, word)
		}
	}

	return words
}

// Hits counts the words that text has, also as the start of a longer word, so
// that a singular finds its plural. The words are those of In.
func Hits(text string, words []string) int {
	has := split(text)
	count := 0

	for _, word := range words {
		if slices.ContainsFunc(has, func(other string) bool { return strings.HasPrefix(other, word) }) {
			count++
		}
	}

	return count
}

func split(text string) []string {
	plain := strings.Map(func(char rune) rune {
		if unicode.Is(unicode.Mn, char) {
			return -1
		}

		return unicode.ToLower(char)
	}, norm.NFD.String(text))

	return strings.FieldsFunc(plain, func(char rune) bool { return !unicode.IsLetter(char) && !unicode.IsDigit(char) })
}
