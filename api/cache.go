package api

import (
	"sync"
	"time"
)

type cacheEntry struct {
	data      []byte
	expiresAt time.Time
}

// responseCache stores raw JSON response payloads with a per-entry TTL.
// Storing raw bytes guarantees every caller decodes into its own value and can
// never mutate shared cached state.
type responseCache struct {
	mu      sync.RWMutex
	entries map[string]cacheEntry
}

func newResponseCache() *responseCache {
	return &responseCache{entries: make(map[string]cacheEntry)}
}

func (c *responseCache) get(key string) ([]byte, bool) {
	if c == nil {
		return nil, false
	}
	c.mu.RLock()
	entry, ok := c.entries[key]
	c.mu.RUnlock()
	if !ok || time.Now().After(entry.expiresAt) {
		return nil, false
	}
	return entry.data, true
}

func (c *responseCache) set(key string, data []byte, ttl time.Duration) {
	if c == nil || ttl <= 0 {
		return
	}
	copied := make([]byte, len(data))
	copy(copied, data)

	c.mu.Lock()
	c.entries[key] = cacheEntry{
		data:      copied,
		expiresAt: time.Now().Add(ttl),
	}
	c.mu.Unlock()
}

func (c *responseCache) delete(key string) {
	if c == nil {
		return
	}
	c.mu.Lock()
	delete(c.entries, key)
	c.mu.Unlock()
}
