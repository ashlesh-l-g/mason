package tidemarkapp

import (
	"errors"
	"slices"

	"example.com/tidemark/tidemark"
)

func KeepLong(items []string, batch, minLen int) ([]string, error) {
	if batch < 1 {
		return nil, errors.New("batch must be at least 1")
	}
	b := tidemark.Open(batch)
	var out []string
	for part := range slices.Chunk(items, batch) {
		for _, it := range part {
			if _, err := b.Pour(it); err != nil {
				return nil, err
			}
		}
		b.Settle()
		kept, err := b.Drain(func(s string) tidemark.Verdict {
			if len(s) >= minLen {
				return tidemark.Keep
			}
			return tidemark.Spill
		})
		if err != nil {
			return nil, err
		}
		out = append(out, kept...)
	}
	return out, nil
}
