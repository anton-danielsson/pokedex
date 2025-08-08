package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	mu      sync.Mutex
	entries map[string]cacheEntry
}

func NewCache(interval time.Duration) *Cache {
	c := new(Cache)
	c.entries = map[string]cacheEntry{}

	go c.readLoop(interval)

	return c
}

func (c *Cache) readLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)

	for t := range ticker.C {
		c.mu.Lock()
		for k, v := range c.entries {
			if v.createdAt.Add(interval).Compare(t.UTC()) < 0 {
				delete(c.entries, k)
			}
		}
		c.mu.Unlock()
	}
}

func (c *Cache) Add(key string, value []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[key] = cacheEntry{val: value, createdAt: time.Now().UTC()}
}

func (c *Cache) Get(key string) (value []byte, found bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, found := c.entries[key]
	return entry.val, found
}
