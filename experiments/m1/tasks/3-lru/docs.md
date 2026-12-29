Package `container/list` implements a doubly linked list.

- `(*List).PushFront(v any) *Element` inserts a new element at the front and returns it.
- `(*List).MoveToFront(e *Element)` moves an existing element to the front.
- `(*List).Back() *Element` returns the last element, or nil if the list is empty.
- `(*List).Remove(e *Element) any` removes e from the list and returns `e.Value`.
- `(*List).Len() int` returns the number of elements.
- `Element.Value any` is the stored value. Use a type assertion to read it.
- The built-in `delete(m, key)` removes a key from a map. Removing a list element does not affect any map that refers to it.
