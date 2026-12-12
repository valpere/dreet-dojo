package kata

import "testing"

func want(t *testing.T, c *Cache, key string, v int, ok bool) {
	t.Helper()
	got, found := c.Get(key)
	if found != ok || got != v {
		t.Fatalf("Get(%q) = %d %v, want %d %v", key, got, found, v, ok)
	}
}

func TestEvictsLeastRecentlyUsed(t *testing.T) {
	c := New(2)
	c.Put("a", 1)
	c.Put("b", 2)
	want(t, c, "a", 1, true) // b is now the oldest
	c.Put("c", 3)
	want(t, c, "b", 0, false)
	want(t, c, "a", 1, true)
	want(t, c, "c", 3, true)
}

func TestPutRefreshesAndUpdates(t *testing.T) {
	c := New(2)
	c.Put("a", 1)
	c.Put("b", 2)
	c.Put("a", 10) // b is now the oldest
	c.Put("c", 3)
	want(t, c, "a", 10, true)
	want(t, c, "b", 0, false)
	if c.Len() != 2 {
		t.Fatalf("Len = %d", c.Len())
	}
}

func TestZeroCapacity(t *testing.T) {
	c := New(0)
	c.Put("a", 1)
	want(t, c, "a", 0, false)
	if c.Len() != 0 {
		t.Fatalf("Len = %d", c.Len())
	}
}
