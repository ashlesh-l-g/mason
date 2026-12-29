Change `Do` in `retry.go` so that it can be cancelled. The new signature is:

    func Do(ctx context.Context, attempts int, delay time.Duration, fn func(context.Context) error) error

Requirements:
- Pass `ctx` to every call of `fn`.
- If `ctx` is already done before a call, do not call `fn` again.
- If `ctx` becomes done while waiting between calls, stop waiting immediately.
- When stopping because of `ctx`, return an error for which `errors.Is(err, ctx.Err())` is true. If `fn` has already failed, `errors.Is` must also find the last error from `fn`.
- When all attempts fail, return an error for which `errors.Is` finds the last error from `fn`. Do not wait after the last attempt.
- Return nil as soon as `fn` succeeds.
- If `attempts` is less than 1, return a non-nil error without calling `fn`.
- Use only the standard library.
