package kata

import (
	"context"
	"time"
)

// RunPeriodic calls fn every d until ctx is cancelled.
func RunPeriodic(ctx context.Context, d time.Duration, fn func()) {
	if d <= 0 {
		return
	}
	ticker := time.NewTicker(d)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			fn()
		}
	}
}
