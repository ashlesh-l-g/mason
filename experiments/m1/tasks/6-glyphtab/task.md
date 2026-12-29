Complete `report.go` by adding this function. Use the `glyphtab` library, which is already part of the project and imported as `example.com/glyphtab/glyphtab`, to build the table.

    func Stock(items []Item) (string, error)

Requirements:
- The table has two columns with the headings `Item` and `Qty`.
- Align the `Qty` column to the right. Leave `Item` aligned to the left.
- Add one row per item, ordered by name. Do not change the order of the caller's slice.
- Finish with a footer row containing `Total` and the sum of all quantities.
- Return the table text exactly as the library produces it, and return any error from the library.
- Keep the `Item` type unchanged. Do not change the library.
