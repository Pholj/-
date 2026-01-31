package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	cache map[string]cacheEntry
	mux *sync.Mutex
}

type cacheEntry struct {
	val []byte
	createdAt time.Time
}


func NewCache(interval time.Duration) Cache {
	c := Cache{
		cache: make(map[string]cacheEntry),
		mux: &sync.Mutex{},
	}
	go c.reaploop(interval)
	return c

}

func (c *Cache) Add(key string, value []byte) {
	c.mux.Lock()
	defer c.mux.Unlock()
	c.cache[key] = cacheEntry{
		val:       value,
		createdAt: time.Now(),
	}
} 

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mux.Lock()
	defer c.mux.Unlock()
	val, exists := c.cache[key] 
	return val.val, exists
}

func (c *Cache) reaploop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for range ticker.C{
		c.Reap(interval)
	}
}

func (c *Cache) Reap(interval time.Duration) {
	c.mux.Lock()
	defer c.mux.Unlock()
	for key, value := range c.cache {
		if time.Since(value.createdAt) > interval {
			delete(c.cache, key)
		}
	}
}