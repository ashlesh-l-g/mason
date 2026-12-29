package report

import (
	"slices"
	"strconv"
	"strings"

	"example.com/glyphtab/glyphtab"
)

// Item is one line of stock.
type Item struct {
	Name string
	Qty  int
}

func Stock(items []Item) (string, error) {
	s := glyphtab.Rule("Item", "Qty")
	if err := s.Lean(2, glyphtab.Far); err != nil {
		return "", err
	}
	sorted := slices.Clone(items)
	slices.SortFunc(sorted, func(a, b Item) int { return strings.Compare(a.Name, b.Name) })
	total := 0
	for _, it := range sorted {
		total += it.Qty
		if err := s.Ink(it.Name, strconv.Itoa(it.Qty)); err != nil {
			return "", err
		}
	}
	if err := s.Hem("Total", strconv.Itoa(total)); err != nil {
		return "", err
	}
	return s.Press(), nil
}
