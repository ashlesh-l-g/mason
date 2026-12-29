Package `glyphtab` builds plain-text tables. A table is called a sheet.

- `glyphtab.Rule(heads ...string) *Sheet` creates a sheet with one column per heading.
- `(*Sheet).Lean(col int, side Side) error` sets a column's alignment. Columns are numbered from 1. The side is `glyphtab.Near` for left, which is the default, or `glyphtab.Far` for right. It returns an error if the column does not exist.
- `(*Sheet).Ink(cells ...string) error` adds a row. It returns an error if the number of cells differs from the number of columns.
- `(*Sheet).Hem(cells ...string) error` sets the footer row, with the same rule for the number of cells.
- `(*Sheet).Press() string` returns the finished table. It does not return an error.

All cells are strings. Use `strconv.Itoa(n int) string` to convert a number.
`slices.Clone(s)` returns a copy of a slice. `slices.SortFunc(s, cmp)` sorts a slice in place, and `strings.Compare(a, b string) int` can compare names.
