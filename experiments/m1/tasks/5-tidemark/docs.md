Package `tidemark` holds strings in a basin of limited depth and filters them.

- `tidemark.Open(depth int) *Basin` creates a basin that holds at most `depth` items.
- `(*Basin).Pour(item string) (int, error)` adds one item. The number returned is the space left after adding it. If the basin is already full, it adds nothing and returns `tidemark.ErrFull`.
- `(*Basin).Settle()` marks the basin as ready. It returns nothing. It must be called after the last Pour and before Drain.
- `(*Basin).Drain(fn func(item string) Verdict) ([]string, error)` calls fn for each item in the order poured and returns the items for which fn returned `tidemark.Keep`. Items for which it returned `tidemark.Spill` are discarded. The basin is then empty and can be filled again. If Settle was not called since the last Pour, or since the last Drain, it returns `tidemark.ErrUnsettled`.
