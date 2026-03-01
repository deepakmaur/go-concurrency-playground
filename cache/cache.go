package cache

import "sync"

type Cache struct {
	data map[string]int
	mu   sync.RWMutex
}

func NewCache() *Cache {
	return &Cache{
		data: make(map[string]int),
	}
}

//Increment
func (c *Cache) Increment(url string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[url]++
}

// Read only
func (c *Cache) Get(url string) int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.data[url]
}

func (c *Cache) GetAll() map[string]int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	copier := make(map[string]int)

	for key, value := range c.data {
		copier[key] = value
	}
	return copier

}

func (c *Cache) Delete(url string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.data, url)

}

func (c *Cache) TopN(n int) map[string]int {
	c.mu.RLock()
	defer c.mu.RUnlock()

	result := make(map[string]int)

	for url, count := range c.data {
		if count == n {
			result[url] = count
		}
	}

	return result
}
