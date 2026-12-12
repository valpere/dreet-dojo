package kata

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRunsEveryJobWithFullConcurrency(t *testing.T) {
	const workers = 3
	var active, peak, sum atomic.Int32
	var once sync.Once
	full := make(chan struct{})
	err := Run(context.Background(), workers, []int{1, 2, 3, 4, 5, 6}, func(_ context.Context, job int) error {
		n := active.Add(1)
		defer active.Add(-1)
		for old := peak.Load(); n > old && !peak.CompareAndSwap(old, n); old = peak.Load() {
		}
		if n == workers {
			once.Do(func() { close(full) })
		}
		select {
		case <-full:
		case <-time.After(time.Second):
		}
		sum.Add(int32(job))
		return nil
	})
	if err != nil || sum.Load() != 21 || peak.Load() != workers || active.Load() != 0 {
		t.Fatalf("err=%v sum=%d peak=%d active=%d", err, sum.Load(), peak.Load(), active.Load())
	}
}

func TestFirstErrorStopsThePool(t *testing.T) {
	boom := errors.New("boom")
	var calls, active atomic.Int32
	err := Run(context.Background(), 3, make([]int, 1000), func(ctx context.Context, _ int) error {
		active.Add(1)
		defer active.Add(-1)
		if calls.Add(1) == 1 {
			return boom
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
			return errors.New("context was not cancelled")
		}
	})
	if !errors.Is(err, boom) || calls.Load() > 30 || active.Load() != 0 {
		t.Fatalf("err=%v calls=%d active=%d", err, calls.Load(), active.Load())
	}
}

func TestCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var calls atomic.Int32
	err := Run(ctx, 2, make([]int, 1000), func(context.Context, int) error { calls.Add(1); return nil })
	if !errors.Is(err, context.Canceled) || calls.Load() > 30 {
		t.Fatalf("err=%v calls=%d", err, calls.Load())
	}
}
