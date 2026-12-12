package kata

import "time"

// Bucket is a token bucket rate limiter.
type Bucket struct {
	// TODO
}

// NewBucket returns a full bucket.
func NewBucket(rate float64, burst int, clock func() time.Time) *Bucket { return &Bucket{} }

// Allow takes one token if there is one.
func (b *Bucket) Allow() bool { return false }
