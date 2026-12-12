package kata

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time          { return c.t }
func (c *clock) advance(d time.Duration) { c.t = c.t.Add(d) }

func take(b *Bucket) (n int) {
	for n < 100 && b.Allow() {
		n++
	}
	return n
}

func TestBucketRefill(t *testing.T) {
	c := &clock{time.Unix(1000, 0)}
	b := NewBucket(2, 3, c.now)
	steps := []struct {
		after time.Duration
		want  int
	}{
		{0, 3},
		{500 * time.Millisecond, 1},
		{250 * time.Millisecond, 0},
		{250 * time.Millisecond, 1},
		{time.Hour, 3},
	}
	for i, s := range steps {
		c.advance(s.after)
		if got := take(b); got != s.want {
			t.Fatalf("step %d: %d tokens, want %d", i, got, s.want)
		}
	}
}

func TestBucketConcurrent(t *testing.T) {
	now := time.Unix(1000, 0)
	b := NewBucket(1, 50, func() time.Time { return now })
	var allowed atomic.Int32
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			if b.Allow() {
				allowed.Add(1)
			}
		})
	}
	wg.Wait()
	if allowed.Load() != 50 {
		t.Fatalf("allowed %d, want 50", allowed.Load())
	}
}
