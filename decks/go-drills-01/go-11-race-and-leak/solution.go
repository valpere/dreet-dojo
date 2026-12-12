package kata

import (
	"context"
	"sync"
)

// Cache is a string map shared between goroutines.
type Cache struct {
	mu   sync.RWMutex
	data map[string]int
}

// NewCache returns an empty cache.
func NewCache() *Cache { return &Cache{data: map[string]int{}} }

// Set stores v under key.
func (c *Cache) Set(key string, v int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = v
}

// Get returns the value of key.
func (c *Cache) Get(key string) (int, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.data[key]
	return v, ok
}

// Await runs work and returns its result unless ctx ends first.
func Await(ctx context.Context, work func() int) (int, error) {
	result := make(chan int, 1)
	go func() { result <- work() }()
	select {
	case v := <-result:
		return v, nil
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}
