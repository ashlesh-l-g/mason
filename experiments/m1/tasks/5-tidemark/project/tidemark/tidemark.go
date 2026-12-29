// Package tidemark is a made-up library for the M1 experiment.
package tidemark

import "errors"

var (
	ErrFull      = errors.New("tidemark: basin is full")
	ErrUnsettled = errors.New("tidemark: basin is not settled")
)

type Verdict int

const (
	Spill Verdict = iota
	Keep
)

type Basin struct {
	depth   int
	items   []string
	settled bool
}

func Open(depth int) *Basin { return &Basin{depth: depth} }

func (b *Basin) Pour(item string) (int, error) {
	if len(b.items) >= b.depth {
		return 0, ErrFull
	}
	b.items = append(b.items, item)
	b.settled = false
	return b.depth - len(b.items), nil
}

func (b *Basin) Settle() { b.settled = true }

func (b *Basin) Drain(fn func(item string) Verdict) ([]string, error) {
	if !b.settled {
		return nil, ErrUnsettled
	}
	var kept []string
	for _, it := range b.items {
		if fn(it) == Keep {
			kept = append(kept, it)
		}
	}
	b.items = nil
	b.settled = false
	return kept, nil
}
