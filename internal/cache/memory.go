package cache

import (
	"container/list"
	"context"
	"sync"
	"time"
)

type Item struct {
	key        string
	value      interface{}
	expiration int64
}

func (item *Item) CheckExpired() bool {
	if item.expiration < time.Now().Unix() {
		return true
	}
	return false
}

func (item *Item) GetValue() interface{} {
	return item.value
}

type InMemoryCache struct {
	capacity  int
	ttl       int
	enableLru bool
	items     map[string]*list.Element
	List      *list.List
	mu        sync.Mutex
}

func NewInMemoryCache(capacity, ttlSecond int, enableLru bool) *InMemoryCache {
	return &InMemoryCache{
		capacity:  capacity,
		ttl:       ttlSecond,
		enableLru: enableLru,
		items:     make(map[string]*list.Element),
		List:      list.New(),
	}
}

func (c *InMemoryCache) Put(ctx context.Context, key string, value interface{}) (err error) {
	if c.capacity == 0 {
		return nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	expiration := time.Now().Unix() + int64(c.ttl)

	if element, exists := c.items[key]; exists {
		c.List.MoveToFront(element)
		element.Value.(*Item).value = value
		element.Value.(*Item).expiration = expiration
		return
	}

	if c.List.Len() > c.capacity {
		c.removeOldest()
	}

	item := &Item{key: key, value: value, expiration: expiration}
	element := c.List.PushFront(item)
	c.items[key] = element

	return nil
}

func (c *InMemoryCache) Get(ctx context.Context, key string) (interface{}, error) {
	if c.capacity == 0 {
		return nil, nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if element, exists := c.items[key]; exists {
		if c.enableLru {
			c.List.MoveToFront(element)
		}
		return element.Value.(*Item), nil
	}

	return nil, nil
}

func (c *InMemoryCache) Delete(ctx context.Context, key string) error {
	if c.capacity == 0 {
		return nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if element, found := c.items[key]; found {
		c.List.Remove(element)
		delete(c.items, key)
	}
	return nil
}

func (c *InMemoryCache) GetCacheType() string {
	return CacheTypeInMemory
}

func (c *InMemoryCache) removeOldest() {
	if e := c.List.Back(); e != nil {
		c.removeElement(e)
	}
}

func (c *InMemoryCache) removeElement(e *list.Element) {
	c.List.Remove(e)
	delete(c.items, e.Value.(*Item).key)
}
