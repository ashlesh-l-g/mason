package topwords

import (
	"slices"
	"testing"
)

func TestTopWords(t *testing.T) {
	cases := []struct {
		name, text string
		n          int
		want       []WordCount
	}{
		{"order and ties", "b a c b, a! d", 3, []WordCount{{"a", 2}, {"b", 2}, {"c", 1}}},
		{"case", "Go go GO rust", 1, []WordCount{{"go", 3}}},
		{"digits and separators", "x1_x1-y2", 5, []WordCount{{"x1", 2}, {"y2", 1}}},
		{"unicode", "Élan élan été", 2, []WordCount{{"élan", 2}, {"été", 1}}},
		{"fewer than n", "one", 10, []WordCount{{"one", 1}}},
		{"zero", "one", 0, nil},
		{"negative", "one", -1, nil},
		{"no words", " ,.! ", 3, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := TopWords(c.text, c.n); !slices.Equal(got, c.want) {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}
