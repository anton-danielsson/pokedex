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
	mu       sync.Mutex
	interval time.Duration
	entries  map[string]cacheEntry
	ticker   *time.Ticker
}

func NewCache(interval time.Duration) *Cache {
	c := new(Cache)
	c.interval = interval
	c.entries = map[string]cacheEntry{}
	c.ticker = time.NewTicker(interval)

	c.readLoop()

	return c
}

func (c *Cache) readLoop() {
	done := make(chan bool)
	go func() {
		for {
			select {
			case <-done:
				return
			case t := <-c.ticker.C:
				c.mu.Lock()
				for k, v := range c.entries {
					if v.createdAt.Add(c.interval).Compare(t) < 0 {
						delete(c.entries, k)
					}
				}
				c.mu.Unlock()
			}
		}
	}()
}

func (c *Cache) Add(key string, value []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[key] = cacheEntry{val: value, createdAt: time.Now()}
}

func (c *Cache) Get(key string) (value []byte, found bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, found := c.entries[key]
	return entry.val, found
}
