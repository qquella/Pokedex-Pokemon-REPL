package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	Item     map[string]cacheEntry
	interval time.Duration
	mux      sync.Mutex
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(itv time.Duration) *Cache {
	cac := Cache{
		Item:     make(map[string]cacheEntry),
		interval: itv,
	}

	go cac.reapLoop()
	return &cac
}

func (c *Cache) Add(key string, v []byte) {
	c.mux.Lock()
	defer c.mux.Unlock()
	cEnt := cacheEntry{createdAt: time.Now(), val: v}
	c.Item[key] = cEnt
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mux.Lock()
	defer c.mux.Unlock()
	entry, ok := c.Item[key]
	return entry.val, ok
}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for range ticker.C {
		c.mux.Lock()
		for k, e := range c.Item {
			if time.Since(e.createdAt) >= c.interval {
				delete(c.Item, k)
			}
		}
		c.mux.Unlock()
	}

}
