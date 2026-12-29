package topwords

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
)

// WordCount is a word and how often it appears.
type WordCount struct {
	Word  string
	Count int
}

func TopWords(text string, n int) []WordCount {
	if n <= 0 {
		return nil
	}
	counts := map[string]int{}
	for _, w := range strings.FieldsFunc(text, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		counts[strings.ToLower(w)]++
	}
	var out []WordCount
	for w, c := range counts {
		out = append(out, WordCount{w, c})
	}
	slices.SortFunc(out, func(a, b WordCount) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Word, b.Word))
	})
	return out[:min(n, len(out))]
}
