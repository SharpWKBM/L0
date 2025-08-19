package cache

import (
	"github.com/SharpWKBM/L0/pkg/models"
	"sync"
)

type Cache struct {
	data map[string]models.Order
	mu   sync.RWMutex
}

func NewCache() *Cache {
	return &Cache{
		data: make(map[string]models.Order),
	}
}

func (c *Cache) Get(id string) (models.Order, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	order, ok := c.data[id]
	return order, ok
}

func (c *Cache) Set(id string, order models.Order) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[id] = order
}
