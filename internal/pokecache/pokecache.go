package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	requestCache map[string]cacheEntry
	mu           sync.RWMutex
	done         chan struct{}
}

type cacheEntry struct {
	createdAt time.Time
	data      []byte
}

func NewCache(interval time.Duration) *Cache {
	newCache := &Cache{
		requestCache: make(map[string]cacheEntry),
		done:         make(chan struct{}),
	}
	go newCache.reapLoop(interval)

	return newCache
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.requestCache[key] = cacheEntry{
		createdAt: time.Now(),
		data:      val,
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	cache, ok := c.requestCache[key]
	return cache.data, ok
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.mu.Lock()
			for key, entry := range c.requestCache {
				if time.Since(entry.createdAt) > interval {
					delete(c.requestCache, key)
				}
			}
			c.mu.Unlock()
		case <-c.done:
			return
		}
	}
}

func (c *Cache) Stop() {
	close(c.done)
}
