// Package retry runs an operation until it succeeds.
package retry

import (
	"fmt"
	"time"
)

// Do calls fn up to attempts times and waits for delay between calls.
// It returns nil as soon as fn succeeds.
func Do(attempts int, delay time.Duration, fn func() error) error {
	var err error
	for i := 0; i < attempts; i++ {
		if err = fn(); err == nil {
			return nil
		}
		time.Sleep(delay)
	}
	return fmt.Errorf("failed after %d attempts: %v", attempts, err)
}
