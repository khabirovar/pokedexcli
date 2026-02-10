package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	Entries  map[string]cacheEntry
	mu       *sync.Mutex
	interval time.Duration
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) *Cache {

	ca := &Cache{
		Entries:  make(map[string]cacheEntry),
		mu:       &sync.Mutex{},
		interval: interval,
	}
	go func(ca *Cache) {
		time.Sleep(interval)
		ca.reapLoop()
	}(ca)
	return ca
}

func (c *Cache) Add(key string, val []byte) {
	entry := cacheEntry{
		val:       val,
		createdAt: time.Now(),
	}
	c.mu.Lock()
	c.Entries[key] = entry
	c.mu.Unlock()
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	entry, ok := c.Entries[key]
	if ok {
		delete(c.Entries, key)
	}
	c.mu.Unlock()
	if !ok {
		return []byte(""), ok
	}
	return entry.val, true
}

func (c *Cache) reapLoop() {
	c.mu.Lock()
	to_delete := make([]string, 0, len(c.Entries))
	for key, entry := range c.Entries {
		if time.Now().Sub(entry.createdAt) > c.interval {
			to_delete = append(to_delete, key)
		}
	}
	for _, key := range to_delete {
		delete(c.Entries, key)
	}
	c.mu.Unlock()
}
