package core

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/timholm/tool-mesh/internal/storage"
	"github.com/timholm/tool-mesh/pkg/sdk"
)

// Registry manages the lifecycle of tools in the mesh.
type Registry struct {
	mu    sync.RWMutex
	store storage.Store
	// in-memory index for fast lookups
	byID   map[string]*sdk.Tool
	byName map[string]*sdk.Tool
}

// NewRegistry creates a Registry backed by the given store.
func NewRegistry(store storage.Store) (*Registry, error) {
	r := &Registry{
		store:  store,
		byID:   make(map[string]*sdk.Tool),
		byName: make(map[string]*sdk.Tool),
	}

	// Warm up the in-memory index from persistent storage.
	tools, err := store.ListTools(storage.ToolFilter{})
	if err != nil {
		return nil, fmt.Errorf("warming registry: %w", err)
	}
	for _, t := range tools {
		r.byID[t.ID] = t
		r.byName[t.Name] = t
	}

	return r, nil
}

// Register adds or replaces a tool in the registry.
// The tool is validated before registration.
func (r *Registry) Register(tool *sdk.Tool) error {
	if tool == nil {
		return fmt.Errorf("tool is nil")
	}

	result := ValidateSchema(tool)
	if !result.Valid {
		msgs := make([]string, 0, len(result.Errors))
		for _, e := range result.Errors {
			msgs = append(msgs, e.Error())
		}
		return fmt.Errorf("invalid tool schema: %s", strings.Join(msgs, "; "))
	}

	now := time.Now()
	if tool.CreatedAt.IsZero() {
		tool.CreatedAt = now
	}
	tool.UpdatedAt = now

	if err := r.store.SaveTool(tool); err != nil {
		return fmt.Errorf("persisting tool: %w", err)
	}

	r.mu.Lock()
	r.byID[tool.ID] = tool
	r.byName[tool.Name] = tool
	r.mu.Unlock()

	return nil
}

// Deregister removes a tool from the registry by ID.
func (r *Registry) Deregister(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	tool, ok := r.byID[id]
	if !ok {
		return fmt.Errorf("tool %q not found", id)
	}

	if err := r.store.DeleteTool(id); err != nil {
		return fmt.Errorf("deleting tool from store: %w", err)
	}

	delete(r.byID, id)
	delete(r.byName, tool.Name)
	return nil
}

// Get retrieves a tool by ID.
func (r *Registry) Get(id string) (*sdk.Tool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tool, ok := r.byID[id]
	if !ok {
		return nil, fmt.Errorf("tool %q not found", id)
	}
	return tool, nil
}

// GetByName retrieves a tool by name.
func (r *Registry) GetByName(name string) (*sdk.Tool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tool, ok := r.byName[name]
	if !ok {
		return nil, fmt.Errorf("tool with name %q not found", name)
	}
	return tool, nil
}

// List returns all registered tools, optionally filtered.
func (r *Registry) List(filter storage.ToolFilter) ([]*sdk.Tool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var tools []*sdk.Tool
	for _, t := range r.byID {
		if filter.Protocol != "" && t.Protocol != filter.Protocol {
			continue
		}
		if filter.NameLike != "" && !strings.Contains(strings.ToLower(t.Name), strings.ToLower(filter.NameLike)) {
			continue
		}
		if len(filter.Tags) > 0 && !hasAnyTag(t.Tags, filter.Tags) {
			continue
		}
		tools = append(tools, t)
	}
	return tools, nil
}

// Search returns tools whose name or description contains the query string.
func (r *Registry) Search(query string) []*sdk.Tool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	q := strings.ToLower(query)
	var results []*sdk.Tool
	for _, t := range r.byID {
		if strings.Contains(strings.ToLower(t.Name), q) ||
			strings.Contains(strings.ToLower(t.Description), q) {
			results = append(results, t)
		}
	}
	return results
}

// Count returns the number of registered tools.
func (r *Registry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.byID)
}

// Protocols returns a deduplicated list of protocols present in the registry.
func (r *Registry) Protocols() []sdk.ProtocolType {
	r.mu.RLock()
	defer r.mu.RUnlock()

	seen := make(map[sdk.ProtocolType]bool)
	for _, t := range r.byID {
		seen[t.Protocol] = true
	}

	protocols := make([]sdk.ProtocolType, 0, len(seen))
	for p := range seen {
		protocols = append(protocols, p)
	}
	return protocols
}

// hasAnyTag is a local copy so registry doesn't depend on storage internals.
func hasAnyTag(toolTags, filterTags []string) bool {
	set := make(map[string]bool, len(toolTags))
	for _, t := range toolTags {
		set[t] = true
	}
	for _, t := range filterTags {
		if set[t] {
			return true
		}
	}
	return false
}
