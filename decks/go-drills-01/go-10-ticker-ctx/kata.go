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
	// TODO: start a ticker, call fn on every tick, stop on ctx.
}
