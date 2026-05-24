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
	mu sync.Mutex
	cE map[string]cacheEntry
}

func NewCache(interval time.Duration) *Cache {
	c := &Cache{
		cE: make(map[string]cacheEntry),
	}
	go c.reapLoop(interval)
	return c
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	for range ticker.C {
		cutoff := time.Now().Add(-interval)
		c.mu.Lock()
		for key, entry := range c.cE {
			if entry.createdAt.Before(cutoff) {
				delete(c.cE, key)
			}
		}
		c.mu.Unlock()
	}
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
}

func (c *Cache) Get(key string) ([]byte, bool) {
	// ...
}
