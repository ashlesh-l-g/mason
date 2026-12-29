// Package retry runs an operation until it succeeds.
package retry

import (
	"context"
	"errors"
	"fmt"
	"time"
)

func Do(ctx context.Context, attempts int, delay time.Duration, fn func(context.Context) error) error {
	if attempts < 1 {
		return errors.New("attempts must be at least 1")
	}
	var last error
	for i := range attempts {
		if i > 0 {
			select {
			case <-ctx.Done():
			case <-time.After(delay):
			}
		}
		if ctx.Err() != nil {
			return errors.Join(ctx.Err(), last)
		}
		if last = fn(ctx); last == nil {
			return nil
		}
	}
	return fmt.Errorf("failed after %d attempts: %w", attempts, last)
}
