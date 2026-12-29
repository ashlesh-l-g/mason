Complete `process.go` by adding this function. Use the `tidemark` library, which is already part of the project and imported as `example.com/tidemark/tidemark`.

    func KeepLong(items []string, batch, minLen int) ([]string, error)

Requirements:
- Send the items through a tidemark basin in batches of at most `batch` items, in their original order. The basin's depth must be `batch`.
- Keep only items that are at least `minLen` bytes long.
- Return all kept items in their original order.
- Return any error from the library. If `batch` is less than 1, return a non-nil error.
- Do not change the library.
