- `ctx.Done() <-chan struct{}` returns a channel that is closed when the context is cancelled or its deadline passes. `ctx.Err() error` is nil until then, and afterwards explains why.
- A `select` statement waits until one of its channel cases is ready:

      select {
      case <-ctx.Done():
          // cancelled
      case <-time.After(delay):
          // the delay has passed
      }

- `fmt.Errorf` wraps an error with the verb `%w`, so that `errors.Is(err, target)` finds it. The verb `%v` only copies the text. One call may use `%w` more than once. An operand for `%w` should not be nil.
- `errors.Join(errs ...error) error` wraps several errors and ignores nil values. It returns nil if all of them are nil. `errors.Is` finds each joined error.
