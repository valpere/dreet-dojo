package kata

import "container/list"

type entry struct {
	key string
	val int
}

// Cache is a least-recently-used cache.
type Cache struct {
	capacity int
	order    *list.List
	items    map[string]*list.Element
}

// New returns an empty cache.
func New(capacity int) *Cache {
	return &Cache{capacity: capacity, order: list.New(), items: map[string]*list.Element{}}
}

// Get returns the value of key.
func (c *Cache) Get(key string) (int, bool) {
	el, ok := c.items[key]
	if !ok {
		return 0, false
	}
	c.order.MoveToFront(el)
	return el.Value.(*entry).val, true
}

// Put stores v under key.
func (c *Cache) Put(key string, v int) {
	if el, ok := c.items[key]; ok {
		el.Value.(*entry).val = v
		c.order.MoveToFront(el)
		return
	}
	if c.capacity <= 0 {
		return
	}
	c.items[key] = c.order.PushFront(&entry{key, v})
	if c.order.Len() > c.capacity {
		oldest := c.order.Back()
		c.order.Remove(oldest)
		delete(c.items, oldest.Value.(*entry).key)
	}
}

// Len is the number of stored keys.
func (c *Cache) Len() int { return c.order.Len() }
