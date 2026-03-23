package routing

import (
	"context"
	"fmt"
	"time"

	"github.com/factory/tool-mesh/pkg/sdk"
)

// Executor is the interface satisfied by anything that can run a tool call.
type Executor interface {
	Execute(ctx context.Context, call *sdk.ToolCall) (*sdk.ToolResult, error)
}

// FallbackChain tries a primary executor and falls back through alternates on failure.
type FallbackChain struct {
	primary    Executor
	fallbacks  []Executor
	maxRetries int
	retryDelay time.Duration
}

// NewFallbackChain constructs a FallbackChain.
// maxRetries controls how many times each executor is attempted before moving on.
func NewFallbackChain(primary Executor, fallbacks []Executor, maxRetries int, retryDelay time.Duration) *FallbackChain {
	if maxRetries < 1 {
		maxRetries = 1
	}
	return &FallbackChain{
		primary:    primary,
		fallbacks:  fallbacks,
		maxRetries: maxRetries,
		retryDelay: retryDelay,
	}
}

// Execute tries the primary executor (with retries), then each fallback in order.
// Returns the first successful result or the last error.
func (fc *FallbackChain) Execute(ctx context.Context, call *sdk.ToolCall) (*sdk.ToolResult, error) {
	executors := make([]Executor, 0, 1+len(fc.fallbacks))
	executors = append(executors, fc.primary)
	executors = append(executors, fc.fallbacks...)

	var lastErr error
	for _, exec := range executors {
		for attempt := 0; attempt < fc.maxRetries; attempt++ {
			if attempt > 0 {
				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				case <-time.After(fc.retryDelay):
				}
			}

			result, err := exec.Execute(ctx, call)
			if err == nil && result.Success {
				return result, nil
			}
			if err != nil {
				lastErr = err
			} else {
				lastErr = fmt.Errorf("tool returned failure: %s", result.Error)
			}

			// Do not retry on context cancellation.
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
		}
	}

	return nil, fmt.Errorf("all executors failed; last error: %w", lastErr)
}

// CircuitBreaker wraps an Executor and opens the circuit after repeated failures.
type CircuitBreaker struct {
	executor     Executor
	threshold    int // failures before opening
	timeout      time.Duration
	failures     int
	openUntil    time.Time
	mu           interface{ Lock(); Unlock() }
}

// circuitState represents the state of a circuit breaker.
type circuitState int

const (
	circuitClosed  circuitState = iota // normal operation
	circuitOpen                        // rejecting requests
	circuitHalfOpen                    // probing recovery
)

// simpleMutex is used to give CircuitBreaker a lock without importing sync again.
type simpleMutex struct {
	ch chan struct{}
}

func newSimpleMutex() *simpleMutex {
	m := &simpleMutex{ch: make(chan struct{}, 1)}
	m.ch <- struct{}{}
	return m
}
func (m *simpleMutex) Lock()   { <-m.ch }
func (m *simpleMutex) Unlock() { m.ch <- struct{}{} }

// NewCircuitBreaker wraps exec in a circuit breaker.
func NewCircuitBreaker(exec Executor, failureThreshold int, openTimeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		executor:  exec,
		threshold: failureThreshold,
		timeout:   openTimeout,
		mu:        newSimpleMutex(),
	}
}

// Execute forwards to the wrapped executor, tripping the circuit on failures.
func (cb *CircuitBreaker) Execute(ctx context.Context, call *sdk.ToolCall) (*sdk.ToolResult, error) {
	cb.mu.Lock()
	if cb.failures >= cb.threshold && time.Now().Before(cb.openUntil) {
		cb.mu.Unlock()
		return nil, fmt.Errorf("circuit breaker open for tool %q", call.ToolID)
	}
	cb.mu.Unlock()

	result, err := cb.executor.Execute(ctx, call)
	if err != nil || (result != nil && !result.Success) {
		cb.mu.Lock()
		cb.failures++
		if cb.failures >= cb.threshold {
			cb.openUntil = time.Now().Add(cb.timeout)
		}
		cb.mu.Unlock()
		return result, err
	}

	cb.mu.Lock()
	cb.failures = 0
	cb.mu.Unlock()

	return result, nil
}
