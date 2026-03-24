package cache

import (
	"sync"
	"time"

	"github.com/timholm/tool-mesh/pkg/sdk"
)

// entry is a cache slot holding a tool and its expiration time.
type entry struct {
	tool      *sdk.Tool
	expiresAt time.Time
}

// ToolCache is an in-memory TTL cache for tool schema objects.
// It evicts expired entries lazily on access and proactively on Put.
type ToolCache struct {
	mu       sync.RWMutex
	items    map[string]*entry
	ttl      time.Duration
	maxItems int
}

// New creates a ToolCache with the given TTL and capacity.
func New(ttl time.Duration, maxItems int) *ToolCache {
	if maxItems <= 0 {
		maxItems = 1000
	}
	return &ToolCache{
		items:    make(map[string]*entry),
		ttl:      ttl,
		maxItems: maxItems,
	}
}

// Put stores a tool in the cache under its ID.
func (c *ToolCache) Put(tool *sdk.Tool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.evictExpiredLocked()

	// If still at capacity, remove a random item to make room.
	if len(c.items) >= c.maxItems {
		for k := range c.items {
			delete(c.items, k)
			break
		}
	}

	c.items[tool.ID] = &entry{
		tool:      tool,
		expiresAt: time.Now().Add(c.ttl),
	}
}

// Get retrieves a tool by ID. Returns (nil, false) on cache miss or expiry.
func (c *ToolCache) Get(id string) (*sdk.Tool, bool) {
	c.mu.RLock()
	e, ok := c.items[id]
	c.mu.RUnlock()

	if !ok {
		return nil, false
	}
	if time.Now().After(e.expiresAt) {
		c.mu.Lock()
		delete(c.items, id)
		c.mu.Unlock()
		return nil, false
	}
	return e.tool, true
}

// Delete explicitly removes a tool from the cache.
func (c *ToolCache) Delete(id string) {
	c.mu.Lock()
	delete(c.items, id)
	c.mu.Unlock()
}

// Invalidate removes all cached tools matching a prefix.
func (c *ToolCache) Invalidate(prefix string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for k := range c.items {
		if len(k) >= len(prefix) && k[:len(prefix)] == prefix {
			delete(c.items, k)
		}
	}
}

// Flush empties the entire cache.
func (c *ToolCache) Flush() {
	c.mu.Lock()
	c.items = make(map[string]*entry)
	c.mu.Unlock()
}

// Len returns the number of items currently held (including expired ones not yet evicted).
func (c *ToolCache) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.items)
}

// evictExpiredLocked removes all expired entries; must be called with write lock held.
func (c *ToolCache) evictExpiredLocked() {
	now := time.Now()
	for k, e := range c.items {
		if now.After(e.expiresAt) {
			delete(c.items, k)
		}
	}
}

// Keys returns IDs of all non-expired cached tools.
func (c *ToolCache) Keys() []string {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.evictExpiredLocked()
	keys := make([]string, 0, len(c.items))
	for k := range c.items {
		keys = append(keys, k)
	}
	return keys
}
