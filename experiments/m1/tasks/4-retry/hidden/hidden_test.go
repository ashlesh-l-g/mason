package retry

import (
	"context"
	"errors"
	"testing"
	"time"
)

var errBoom = errors.New("boom")

type ctxKey struct{}

func TestSucceedsAndPassesContext(t *testing.T) {
	ctx := context.WithValue(context.Background(), ctxKey{}, "v")
	calls := 0
	err := Do(ctx, 5, time.Millisecond, func(c context.Context) error {
		calls++
		if c.Value(ctxKey{}) != "v" {
			t.Error("fn did not receive ctx")
		}
		if calls < 3 {
			return errBoom
		}
		return nil
	})
	if err != nil || calls != 3 {
		t.Errorf("err = %v, calls = %d; want nil, 3", err, calls)
	}
}

func TestAllFailNoFinalWait(t *testing.T) {
	calls := 0
	start := time.Now()
	err := Do(context.Background(), 2, 300*time.Millisecond, func(context.Context) error { calls++; return errBoom })
	if !errors.Is(err, errBoom) || calls != 2 {
		t.Errorf("err = %v, calls = %d", err, calls)
	}
	if d := time.Since(start); d > 550*time.Millisecond {
		t.Errorf("took %v; waited after the last attempt", d)
	}
}

func TestAlreadyCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls := 0
	err := Do(ctx, 3, time.Millisecond, func(context.Context) error { calls++; return nil })
	if !errors.Is(err, context.Canceled) || calls != 0 {
		t.Errorf("err = %v, calls = %d; want Canceled, 0", err, calls)
	}
}

func TestCancelledWhileWaiting(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	calls := 0
	start := time.Now()
	err := Do(ctx, 3, 5*time.Second, func(context.Context) error { calls++; return errBoom })
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("took %v; did not stop waiting", d)
	}
	if !errors.Is(err, context.DeadlineExceeded) || !errors.Is(err, errBoom) || calls != 1 {
		t.Errorf("err = %v, calls = %d", err, calls)
	}
}

func TestNoAttempts(t *testing.T) {
	calls := 0
	if err := Do(context.Background(), 0, 0, func(context.Context) error { calls++; return nil }); err == nil || calls != 0 {
		t.Errorf("err = %v, calls = %d; want an error, 0", err, calls)
	}
}
