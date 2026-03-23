package routing

import (
	"sync"
	"time"
)

// tokenBucket implements a token-bucket rate limiter for one resource.
type tokenBucket struct {
	mu        sync.Mutex
	tokens    float64
	maxTokens float64
	refillRate float64 // tokens per second
	lastRefill time.Time
}

func newTokenBucket(ratePerSecond int) *tokenBucket {
	max := float64(ratePerSecond)
	return &tokenBucket{
		tokens:     max,
		maxTokens:  max,
		refillRate: max,
		lastRefill: time.Now(),
	}
}

// Allow returns true and consumes one token if the request is allowed.
func (tb *tokenBucket) Allow() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(tb.lastRefill).Seconds()
	tb.tokens += elapsed * tb.refillRate
	if tb.tokens > tb.maxTokens {
		tb.tokens = tb.maxTokens
	}
	tb.lastRefill = now

	if tb.tokens < 1 {
		return false
	}
	tb.tokens--
	return true
}

// RateLimiter manages per-tool and global rate limits using token buckets.
type RateLimiter struct {
	mu              sync.RWMutex
	global          *tokenBucket
	perTool         map[string]*tokenBucket
	defaultToolRate int
}

// NewRateLimiter creates a RateLimiter with the given global and per-tool limits.
func NewRateLimiter(globalRatePerSec, toolRatePerSec int) *RateLimiter {
	return &RateLimiter{
		global:          newTokenBucket(globalRatePerSec),
		perTool:         make(map[string]*tokenBucket),
		defaultToolRate: toolRatePerSec,
	}
}

// Allow returns true if both the global and per-tool limits allow the request.
func (rl *RateLimiter) Allow(toolID string) bool {
	if !rl.global.Allow() {
		return false
	}
	return rl.toolBucket(toolID).Allow()
}

// SetToolRate overrides the rate limit for a specific tool.
func (rl *RateLimiter) SetToolRate(toolID string, ratePerSec int) {
	rl.mu.Lock()
	rl.perTool[toolID] = newTokenBucket(ratePerSec)
	rl.mu.Unlock()
}

// RemoveToolRate removes any custom rate limit for a tool, reverting to default.
func (rl *RateLimiter) RemoveToolRate(toolID string) {
	rl.mu.Lock()
	delete(rl.perTool, toolID)
	rl.mu.Unlock()
}

func (rl *RateLimiter) toolBucket(toolID string) *tokenBucket {
	rl.mu.RLock()
	b, ok := rl.perTool[toolID]
	rl.mu.RUnlock()
	if ok {
		return b
	}

	rl.mu.Lock()
	defer rl.mu.Unlock()
	// Double-check after acquiring write lock.
	if b, ok = rl.perTool[toolID]; ok {
		return b
	}
	b = newTokenBucket(rl.defaultToolRate)
	rl.perTool[toolID] = b
	return b
}
