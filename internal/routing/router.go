package routing

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"sync/atomic"

	"github.com/factory/tool-mesh/pkg/sdk"
)

// ExecutorEntry pairs a tool with its executor.
type ExecutorEntry struct {
	Tool     *sdk.Tool
	Executor Executor
}

// Router selects an executor for a given tool call based on strategy.
type Router struct {
	mu       sync.RWMutex
	entries  map[string][]*ExecutorEntry // toolID -> []executors
	strategy sdk.RouteStrategy
	rrCounters map[string]*uint64 // round-robin per-tool counter
}

// NewRouter creates a Router with the given routing strategy.
func NewRouter(strategy sdk.RouteStrategy) *Router {
	if strategy == "" {
		strategy = sdk.RouteRoundRobin
	}
	return &Router{
		entries:    make(map[string][]*ExecutorEntry),
		strategy:   strategy,
		rrCounters: make(map[string]*uint64),
	}
}

// Register adds an executor for a tool.
// Multiple executors can be registered for the same tool to enable load balancing.
func (r *Router) Register(tool *sdk.Tool, exec Executor) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.entries[tool.ID] = append(r.entries[tool.ID], &ExecutorEntry{
		Tool:     tool,
		Executor: exec,
	})

	if _, ok := r.rrCounters[tool.ID]; !ok {
		var v uint64
		r.rrCounters[tool.ID] = &v
	}
}

// Deregister removes all executors for a tool.
func (r *Router) Deregister(toolID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.entries, toolID)
	delete(r.rrCounters, toolID)
}

// Route selects and executes the appropriate executor for the given call.
func (r *Router) Route(ctx context.Context, call *sdk.ToolCall) (*sdk.ToolResult, error) {
	exec, err := r.pick(call.ToolID)
	if err != nil {
		return nil, err
	}
	return exec.Execute(ctx, call)
}

// pick selects an executor for toolID using the router's strategy.
func (r *Router) pick(toolID string) (Executor, error) {
	r.mu.RLock()
	entries := r.entries[toolID]
	counter := r.rrCounters[toolID]
	r.mu.RUnlock()

	if len(entries) == 0 {
		return nil, fmt.Errorf("no executor registered for tool %q", toolID)
	}
	if len(entries) == 1 {
		return entries[0].Executor, nil
	}

	switch r.strategy {
	case sdk.RouteRoundRobin:
		idx := atomic.AddUint64(counter, 1) - 1
		return entries[idx%uint64(len(entries))].Executor, nil

	case sdk.RouteRandom:
		return entries[rand.Intn(len(entries))].Executor, nil //nolint:gosec

	case sdk.RoutePrimary:
		return entries[0].Executor, nil

	default:
		return entries[0].Executor, nil
	}
}

// Executors returns all registered executor entries for a tool.
func (r *Router) Executors(toolID string) []*ExecutorEntry {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.entries[toolID]
}

// RegisteredToolIDs returns all tool IDs that have executors.
func (r *Router) RegisteredToolIDs() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	ids := make([]string, 0, len(r.entries))
	for id := range r.entries {
		ids = append(ids, id)
	}
	return ids
}
