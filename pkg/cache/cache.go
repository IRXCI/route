package cache

import (
	"sync"
	"time"

	lru "github.com/hashicorp/golang-lru/v2"
)

// entry хранит значение и время истечения TTL.
type entry[V any] struct {
	value     V
	expiresAt time.Time
}

// Cache — универсальный LRU+TTL кэш.
type Cache[K comparable, V any] struct {
	mu  sync.RWMutex
	lru *lru.Cache[K, *entry[V]]
	ttl time.Duration
}

// New создаёт новый кэш с максимальным размером и TTL для значений.
func New[K comparable, V any](maxEntries int, ttl time.Duration) *Cache[K, V] {
	l, _ := lru.New[K, *entry[V]](maxEntries)
	return &Cache[K, V]{
		lru: l,
		ttl: ttl,
	}
}

// Set добавляет значение в кэш с ключом key.
func (c *Cache[K, V]) Set(key K, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lru.Add(key, &entry[V]{
		value:     value,
		expiresAt: time.Now().Add(c.ttl),
	})
}

// Get возвращает значение по ключу, если оно есть и не истёк TTL.
func (c *Cache[K, V]) Get(key K) (V, bool) {
	c.mu.RLock()
	ent, ok := c.lru.Get(key)
	c.mu.RUnlock()
	if !ok || ent == nil {
		var zero V
		return zero, false
	}
	if time.Now().After(ent.expiresAt) {
		c.Delete(key)
		var zero V
		return zero, false
	}
	return ent.value, true
}

// Delete удаляет значение по ключу.
func (c *Cache[K, V]) Delete(key K) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lru.Remove(key)
}

// Len возвращает текущее количество элементов в кэше.
func (c *Cache[K, V]) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.lru.Len()
}

// Purge полностью очищает кэш.
func (c *Cache[K, V]) Purge() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lru.Purge()
}
