package kata

import (
	"sync"
	"time"
)

// Bucket is a token bucket rate limiter.
type Bucket struct {
	mu                  sync.Mutex
	rate, burst, tokens float64
	last                time.Time
	clock               func() time.Time
}

// NewBucket returns a full bucket.
func NewBucket(rate float64, burst int, clock func() time.Time) *Bucket {
	return &Bucket{rate: rate, burst: float64(burst), tokens: float64(burst), last: clock(), clock: clock}
}

// Allow takes one token if there is one.
func (b *Bucket) Allow() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.clock()
	b.tokens = min(b.burst, b.tokens+now.Sub(b.last).Seconds()*b.rate)
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}
