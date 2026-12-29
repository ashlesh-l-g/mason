The cache in `lru.go` misbehaves. Users report:

1. An entry that was just read with `Get` is sometimes dropped before entries that have not been used for longer.
2. Storing a new value under an existing key can push out other entries, even though the number of keys did not grow.
3. Dropped entries can still be read, and `Len` grows beyond the capacity.

Fix all three problems. Keep the package name, the exported names and the function signatures unchanged. Use only the standard library.
