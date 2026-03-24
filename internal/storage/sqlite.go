// Package storage provides persistent storage for tool-mesh.
// The implementation uses a JSON file on disk, offering the same interface
// that a SQLite-backed implementation would expose.
package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/timholm/tool-mesh/pkg/sdk"
)

// Store is the persistence interface for tools and call records.
type Store interface {
	// Tools
	SaveTool(tool *sdk.Tool) error
	GetTool(id string) (*sdk.Tool, error)
	ListTools(filter ToolFilter) ([]*sdk.Tool, error)
	DeleteTool(id string) error

	// Calls
	SaveCall(call *sdk.ToolCall) error
	GetCall(id string) (*sdk.ToolCall, error)
	ListCalls(toolID string, limit int) ([]*sdk.ToolCall, error)

	// Results
	SaveResult(result *sdk.ToolResult) error
	GetResult(callID string) (*sdk.ToolResult, error)

	// Lifecycle
	Close() error
}

// ToolFilter controls which tools are returned by ListTools.
type ToolFilter struct {
	Protocol sdk.ProtocolType
	Tags     []string
	NameLike string
}

// db is the in-memory representation of the JSON file.
type db struct {
	Tools   map[string]*sdk.Tool       `json:"tools"`
	Calls   map[string]*sdk.ToolCall   `json:"calls"`
	Results map[string]*sdk.ToolResult `json:"results"`
}

// JSONStore implements Store using a JSON file on disk.
type JSONStore struct {
	mu   sync.RWMutex
	path string
	data db
}

// Open opens (or creates) a JSON store at the given path.
func Open(path string) (*JSONStore, error) {
	s := &JSONStore{
		path: path,
		data: db{
			Tools:   make(map[string]*sdk.Tool),
			Calls:   make(map[string]*sdk.ToolCall),
			Results: make(map[string]*sdk.ToolResult),
		},
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("creating storage directory: %w", err)
	}

	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *JSONStore) load() error {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("reading store file: %w", err)
	}
	if err := json.Unmarshal(data, &s.data); err != nil {
		return fmt.Errorf("parsing store file: %w", err)
	}
	if s.data.Tools == nil {
		s.data.Tools = make(map[string]*sdk.Tool)
	}
	if s.data.Calls == nil {
		s.data.Calls = make(map[string]*sdk.ToolCall)
	}
	if s.data.Results == nil {
		s.data.Results = make(map[string]*sdk.ToolResult)
	}
	return nil
}

func (s *JSONStore) flush() error {
	data, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return fmt.Errorf("marshalling store: %w", err)
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("writing store: %w", err)
	}
	return os.Rename(tmp, s.path)
}

// SaveTool inserts or updates a tool record.
func (s *JSONStore) SaveTool(tool *sdk.Tool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if tool.ID == "" {
		return fmt.Errorf("tool ID is required")
	}
	now := time.Now()
	if _, exists := s.data.Tools[tool.ID]; !exists {
		tool.CreatedAt = now
	}
	tool.UpdatedAt = now
	s.data.Tools[tool.ID] = tool
	return s.flush()
}

// GetTool fetches a tool by ID.
func (s *JSONStore) GetTool(id string) (*sdk.Tool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	t, ok := s.data.Tools[id]
	if !ok {
		return nil, fmt.Errorf("tool %q not found", id)
	}
	return t, nil
}

// ListTools returns all tools matching the filter.
func (s *JSONStore) ListTools(filter ToolFilter) ([]*sdk.Tool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*sdk.Tool
	for _, t := range s.data.Tools {
		if filter.Protocol != "" && t.Protocol != filter.Protocol {
			continue
		}
		if filter.NameLike != "" && !strings.Contains(strings.ToLower(t.Name), strings.ToLower(filter.NameLike)) {
			continue
		}
		if len(filter.Tags) > 0 && !hasAnyTag(t.Tags, filter.Tags) {
			continue
		}
		result = append(result, t)
	}
	return result, nil
}

// DeleteTool removes a tool by ID.
func (s *JSONStore) DeleteTool(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.data.Tools[id]; !ok {
		return fmt.Errorf("tool %q not found", id)
	}
	delete(s.data.Tools, id)
	return s.flush()
}

// SaveCall persists a tool call record.
func (s *JSONStore) SaveCall(call *sdk.ToolCall) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if call.ID == "" {
		return fmt.Errorf("call ID is required")
	}
	s.data.Calls[call.ID] = call
	return s.flush()
}

// GetCall retrieves a call by ID.
func (s *JSONStore) GetCall(id string) (*sdk.ToolCall, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	c, ok := s.data.Calls[id]
	if !ok {
		return nil, fmt.Errorf("call %q not found", id)
	}
	return c, nil
}

// ListCalls returns recent calls for a specific tool.
func (s *JSONStore) ListCalls(toolID string, limit int) ([]*sdk.ToolCall, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var calls []*sdk.ToolCall
	for _, c := range s.data.Calls {
		if toolID != "" && c.ToolID != toolID {
			continue
		}
		calls = append(calls, c)
		if limit > 0 && len(calls) >= limit {
			break
		}
	}
	return calls, nil
}

// SaveResult persists a tool execution result.
func (s *JSONStore) SaveResult(result *sdk.ToolResult) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if result.ID == "" {
		return fmt.Errorf("result ID is required")
	}
	s.data.Results[result.ID] = result
	return s.flush()
}

// GetResult retrieves the result for a given call ID.
func (s *JSONStore) GetResult(callID string) (*sdk.ToolResult, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, r := range s.data.Results {
		if r.CallID == callID {
			return r, nil
		}
	}
	return nil, fmt.Errorf("result for call %q not found", callID)
}

// Close is a no-op for the JSON store; data is flushed on every write.
func (s *JSONStore) Close() error {
	return nil
}

func hasAnyTag(toolTags, filterTags []string) bool {
	tagSet := make(map[string]bool, len(toolTags))
	for _, t := range toolTags {
		tagSet[t] = true
	}
	for _, t := range filterTags {
		if tagSet[t] {
			return true
		}
	}
	return false
}
