// Package lru provides a small fixed-size cache.
package lru

import "container/list"

type entry struct {
	key   string
	value int
}

// Cache holds up to a fixed number of entries and drops the least recently
// used entry when it is full. The front of order is the most recently used.
type Cache struct {
	capacity int
	order    *list.List
	items    map[string]*list.Element
}

// New returns an empty cache. Capacity must be at least 1.
func New(capacity int) *Cache {
	return &Cache{capacity: capacity, order: list.New(), items: map[string]*list.Element{}}
}

// Get returns the value for key and marks it as recently used.
func (c *Cache) Get(key string) (int, bool) {
	el, ok := c.items[key]
	if !ok {
		return 0, false
	}
	c.order.MoveToFront(el)
	return el.Value.(*entry).value, true
}

// Put stores value under key and marks it as recently used.
func (c *Cache) Put(key string, value int) {
	if el, ok := c.items[key]; ok {
		el.Value.(*entry).value = value
		c.order.MoveToFront(el)
		return
	}
	c.items[key] = c.order.PushFront(&entry{key, value})
	if c.order.Len() > c.capacity {
		oldest := c.order.Back()
		c.order.Remove(oldest)
		delete(c.items, oldest.Value.(*entry).key)
	}
}

// Len returns the number of entries in the cache.
func (c *Cache) Len() int { return len(c.items) }
