package kata

// Cache is a least-recently-used cache.
type Cache struct {
	// TODO
}

// New returns an empty cache.
func New(capacity int) *Cache { return &Cache{} }

// Get returns the value of key.
func (c *Cache) Get(key string) (int, bool) { return 0, false }

// Put stores v under key.
func (c *Cache) Put(key string, v int) {}

// Len is the number of stored keys.
func (c *Cache) Len() int { return 0 }
