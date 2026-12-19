package pokecache

import (
	"sync"
)

type Cache struct {
	cache map[string][]byte
	mu sync.Mutex
}

func NewCache() *Cache {
	return &Cache{cache: make(map[string][]byte)}
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache[key] = val
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	value, ok := c.cache[key]
	return value, ok
}
