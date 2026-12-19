package core

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"time"
)

type cacheItem struct {
	val any
	exp time.Time
}

type Cache struct {
	mu    sync.RWMutex
	items map[string]cacheItem
}

func NewCache() *Cache {
	return &Cache{items: map[string]cacheItem{}}
}

func (c *Cache) Put(key string, val any, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var exp time.Time
	if ttl > 0 {
		exp = time.Now().Add(ttl)
	}
	c.items[key] = cacheItem{val: val, exp: exp}
}

func (c *Cache) Get(key string) (any, bool) {
	c.mu.RLock()
	item, ok := c.items[key]
	c.mu.RUnlock()
	if !ok {
		return nil, false
	}
	if !item.exp.IsZero() && time.Now().After(item.exp) {
		c.mu.Lock()
		delete(c.items, key)
		c.mu.Unlock()
		return nil, false
	}
	return item.val, true
}

type EventBus struct {
	mu        sync.RWMutex
	listeners map[string][]func(any)
}

func NewEventBus() *EventBus {
	return &EventBus{listeners: map[string][]func(any){}}
}

func (e *EventBus) Listen(name string, fn func(any)) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.listeners[name] = append(e.listeners[name], fn)
}

func (e *EventBus) Dispatch(name string, payload any) int {
	e.mu.RLock()
	fns := append([]func(any){}, e.listeners[name]...)
	e.mu.RUnlock()
	for _, fn := range fns {
		fn(payload)
	}
	return len(fns)
}

func Sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func HmacSign(secret, msg string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(msg))
	return hex.EncodeToString(mac.Sum(nil))
}

func HmacVerify(secret, msg, sig string) bool {
	expected := HmacSign(secret, msg)
	return hmac.Equal([]byte(expected), []byte(sig))
}
