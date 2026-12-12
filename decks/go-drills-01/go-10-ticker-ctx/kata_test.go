package kata

import (
	"context"
	"testing"
	"time"
)

func run(t *testing.T, ctx context.Context, d time.Duration, fn func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		RunPeriodic(ctx, d, fn)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("RunPeriodic did not return")
	}
}

func TestStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	run(t, ctx, 5*time.Millisecond, func() {
		if calls++; calls == 3 {
			cancel()
		}
	})
	// select may still pick a pending tick after cancel, so allow a few.
	if calls < 3 || calls > 10 {
		t.Fatalf("calls = %d, want 3", calls)
	}
}

func TestNonPositiveInterval(t *testing.T) {
	run(t, context.Background(), 0, func() { t.Error("fn called") })
}
