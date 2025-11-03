package pokecache

import(
	"time"
	"sync"
)

type Cache struct {
	data map[string]cacheEntry
	mu *sync.Mutex
}

type cacheEntry struct {
	createdAt time.Time
	val []byte
}

func NewCache(interval time.Duration) Cache {
	cache := Cache{
		data: make(map[string]cacheEntry),
		mu: &sync.Mutex{},
	}

	go cache.reapLoop(interval)

	return cache
}

func (c *Cache) Add(key string, value []byte) {
	//Protecting the map
	c.mu.Lock()
	defer c.mu.Unlock()

	//Creating the cache entry
	newEntry := cacheEntry{
		createdAt: time.Now(),
		val: value,
	}

	//Adding the new entry
	c.data[key] = newEntry

	//Mutex now unlocks for access
}

func (c *Cache) Get(key string) ([]byte, bool) {
	//Protecting the map
	c.mu.Lock()
	defer c.mu.Unlock()

	//Performing the lookup (and checking for existance)
	if data, ok := c.data[key]; ok{
		return data.val, true
	}
	return nil, false
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	for range ticker.C{
		c.mu.Lock()
		for key, entry := range c.data{
			if entry.createdAt.Before(time.Now().Add(-interval)){
				delete(c.data, key)
			}
		}
		c.mu.Unlock()
	}
}