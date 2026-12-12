package kata

import (
	"context"
	"errors"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestCacheConcurrent(t *testing.T) {
	c := NewCache()
	var wg sync.WaitGroup
	for i := range 4 {
		wg.Go(func() {
			c.Set("k", i)
			c.Get("k")
		})
	}
	wg.Wait()
	if _, ok := c.Get("k"); !ok {
		t.Fatal("value lost")
	}
}

func TestAwaitResult(t *testing.T) {
	if v, err := Await(context.Background(), func() int { return 7 }); v != 7 || err != nil {
		t.Fatalf("Await = %d %v", v, err)
	}
}

func TestAwaitDoesNotLeak(t *testing.T) {
	before := runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	release := make(chan struct{})
	for range 10 {
		if _, err := Await(ctx, func() int { <-release; return 1 }); !errors.Is(err, context.Canceled) {
			t.Fatalf("err = %v", err)
		}
	}
	close(release)
	for deadline := time.Now().Add(time.Second); runtime.NumGoroutine() > before; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("%d goroutines leaked", runtime.NumGoroutine()-before)
		}
	}
}
