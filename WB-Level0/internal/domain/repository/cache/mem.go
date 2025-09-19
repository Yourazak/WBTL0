package cache

import (
	"order-service/internal/domain/entities"
	"sync"

	"go.uber.org/zap"
)

type MemCache struct {
	mu   sync.RWMutex
	data map[string]*entities.Order
	log  *zap.SugaredLogger
}

func NewMemCache(l *zap.Logger) *MemCache {
	return &MemCache{
		data: make(map[string]*entities.Order, 100),
		log:  l.Named("cache").Sugar(),
	}
}

func (c *MemCache) Get(id string) (*entities.Order, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if v, ok := c.data[id]; ok {
		c.log.Debugw("cache hit", "order_uid", id)
		return v, true
	}
	c.log.Debugw("cache miss", "order_uid", id)
	return nil, false
}

func (c *MemCache) Set(id string, order *entities.Order) {
	c.mu.Lock()
	c.data[id] = order
	size := len(c.data)
	c.mu.Unlock()

	c.log.Infow("cache set", "order_uid", id, "size", size)
}
