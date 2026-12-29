// Package glyphtab is a made-up library for the M1 experiment.
package glyphtab

import (
	"fmt"
	"strings"
)

type Side int

const (
	Near Side = iota
	Far
)

type Sheet struct {
	heads []string
	sides []Side
	rows  [][]string
	foot  []string
}

func Rule(heads ...string) *Sheet {
	return &Sheet{heads: heads, sides: make([]Side, len(heads))}
}

func (s *Sheet) Lean(col int, side Side) error {
	if col < 1 || col > len(s.heads) {
		return fmt.Errorf("glyphtab: no column %d", col)
	}
	s.sides[col-1] = side
	return nil
}

func (s *Sheet) Ink(cells ...string) error {
	if len(cells) != len(s.heads) {
		return fmt.Errorf("glyphtab: got %d cells, want %d", len(cells), len(s.heads))
	}
	s.rows = append(s.rows, cells)
	return nil
}

func (s *Sheet) Hem(cells ...string) error {
	if len(cells) != len(s.heads) {
		return fmt.Errorf("glyphtab: got %d cells, want %d", len(cells), len(s.heads))
	}
	s.foot = cells
	return nil
}

func (s *Sheet) Press() string {
	all := append([][]string{s.heads}, s.rows...)
	if s.foot != nil {
		all = append(all, s.foot)
	}
	width := make([]int, len(s.heads))
	for _, r := range all {
		for i, c := range r {
			width[i] = max(width[i], len(c))
		}
	}
	var b strings.Builder
	for _, r := range all {
		for i, c := range r {
			if i > 0 {
				b.WriteString(" | ")
			}
			pad := strings.Repeat(" ", width[i]-len(c))
			if s.sides[i] == Far {
				b.WriteString(pad + c)
			} else {
				b.WriteString(c + pad)
			}
		}
		b.WriteString("\n")
	}
	return b.String()
}
