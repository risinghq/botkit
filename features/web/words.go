package web

import (
	"cmp"
	"slices"
	"strings"

	"github.com/risinghq/botkit/internal/words"
)

// minLine is how long a line is that says something, in bytes.
const minLine = 40

func shareOf(text string, wanted []string) float64 {
	return float64(words.Hits(text, wanted)) / float64(len(wanted))
}

// passages returns the lines of text with the most of the wanted words, in their
// order, up to limit characters. The answer is often far from the start of a page.
func passages(text string, wanted []string, limit int) string {
	if len([]rune(text)) <= limit {
		return text
	}

	type line struct {
		position, hits int
		text           string
	}

	contents := strings.Split(text, "\n")
	lines := make([]line, 0, len(contents))

	for position, content := range contents {
		next := line{position: position, hits: words.Hits(content, wanted), text: content}
		// A short line without a word or a number is most often a menu.
		if next.hits > 0 || len(content) >= minLine || strings.ContainsAny(content, "0123456789") {
			lines = append(lines, next)
		}
	}

	slices.SortStableFunc(lines, func(a, b line) int { return cmp.Compare(b.hits, a.hits) })

	var kept []line

	for _, next := range lines {
		next.text = shorten(next.text, limit)
		limit -= len([]rune(next.text))
		kept = append(kept, next)

		if limit <= 0 {
			break
		}
	}

	slices.SortFunc(kept, func(a, b line) int { return cmp.Compare(a.position, b.position) })

	chosen := make([]string, len(kept))
	for position, one := range kept {
		chosen[position] = one.text
	}

	return strings.Join(chosen, "\n")
}
