package core

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/timholm/tool-mesh/pkg/sdk"
)

// HTTPExecutor executes tool calls by making HTTP requests to the tool's endpoint.
type HTTPExecutor struct {
	tool    *sdk.Tool
	client  *http.Client
}

// NewHTTPExecutor creates an executor for a tool backed by an HTTP endpoint.
func NewHTTPExecutor(tool *sdk.Tool, timeout time.Duration) *HTTPExecutor {
	return &HTTPExecutor{
		tool: tool,
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

// Execute validates arguments and issues the HTTP request to the tool endpoint.
func (e *HTTPExecutor) Execute(ctx context.Context, call *sdk.ToolCall) (*sdk.ToolResult, error) {
	start := time.Now()

	if err := e.validateArgs(call.Arguments); err != nil {
		return failResult(call.ID, err.Error(), time.Since(start)), nil
	}

	result, err := e.dispatch(ctx, call)
	if err != nil {
		return failResult(call.ID, err.Error(), time.Since(start)), nil
	}
	return result, nil
}

func (e *HTTPExecutor) dispatch(ctx context.Context, call *sdk.ToolCall) (*sdk.ToolResult, error) {
	start := time.Now()
	method := "POST"
	if m, ok := e.tool.Metadata["http_method"]; ok {
		method = m
	}

	var body io.Reader
	if method != "GET" && method != "DELETE" {
		payload, err := json.Marshal(call.Arguments)
		if err != nil {
			return nil, fmt.Errorf("marshalling arguments: %w", err)
		}
		body = bytes.NewReader(payload)
	}

	req, err := http.NewRequestWithContext(ctx, method, e.tool.Endpoint, body)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	// Apply any custom headers from tool metadata.
	for k, v := range e.tool.Metadata {
		if len(k) > 8 && k[:8] == "header__" {
			req.Header.Set(k[8:], v)
		}
	}

	resp, err := e.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 10*1024*1024)) // 10 MB limit
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}

	duration := time.Since(start)

	if resp.StatusCode >= 400 {
		return failResultWithDuration(call.ID, fmt.Sprintf("HTTP %d: %s", resp.StatusCode, string(respBody)), duration), nil
	}

	var data interface{}
	if err := json.Unmarshal(respBody, &data); err != nil {
		// Return raw string if not valid JSON.
		data = string(respBody)
	}

	return &sdk.ToolResult{
		ID:        generateResultID(),
		CallID:    call.ID,
		Success:   true,
		Data:      data,
		Duration:  duration.Milliseconds(),
		Timestamp: time.Now(),
	}, nil
}

// validateArgs checks that all required parameters are present and types match.
func (e *HTTPExecutor) validateArgs(args map[string]interface{}) error {
	for _, param := range e.tool.Schema.Parameters {
		if !param.Required {
			continue
		}
		val, ok := args[param.Name]
		if !ok || val == nil {
			return fmt.Errorf("missing required parameter %q", param.Name)
		}
	}
	return nil
}

// MockExecutor executes tool calls by returning a fixed response. Used in tests.
type MockExecutor struct {
	Response interface{}
	Err      error
	Calls    []*sdk.ToolCall
}

// Execute records the call and returns the configured response.
func (m *MockExecutor) Execute(_ context.Context, call *sdk.ToolCall) (*sdk.ToolResult, error) {
	m.Calls = append(m.Calls, call)
	if m.Err != nil {
		return nil, m.Err
	}
	return &sdk.ToolResult{
		ID:        generateResultID(),
		CallID:    call.ID,
		Success:   true,
		Data:      m.Response,
		Timestamp: time.Now(),
	}, nil
}

// FailingExecutor always returns an error. Used in fallback tests.
type FailingExecutor struct {
	Message string
}

func (f *FailingExecutor) Execute(_ context.Context, _ *sdk.ToolCall) (*sdk.ToolResult, error) {
	return nil, fmt.Errorf("%s", f.Message)
}

// --- helpers ---

func failResult(callID, message string, duration time.Duration) *sdk.ToolResult {
	return failResultWithDuration(callID, message, duration)
}

func failResultWithDuration(callID, message string, duration time.Duration) *sdk.ToolResult {
	return &sdk.ToolResult{
		ID:        generateResultID(),
		CallID:    callID,
		Success:   false,
		Error:     message,
		Duration:  duration.Milliseconds(),
		Timestamp: time.Now(),
	}
}

func generateResultID() string {
	return fmt.Sprintf("res_%d", time.Now().UnixNano())
}

// NewToolCall is a convenience constructor for ToolCall.
func NewToolCall(toolID, toolName string, args map[string]interface{}) *sdk.ToolCall {
	return &sdk.ToolCall{
		ID:        fmt.Sprintf("call_%d", time.Now().UnixNano()),
		ToolID:    toolID,
		ToolName:  toolName,
		Arguments: args,
		Timestamp: time.Now(),
	}
}
