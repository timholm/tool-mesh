package protocol

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/timholm/tool-mesh/internal/core"
	"github.com/timholm/tool-mesh/pkg/sdk"
)

// mcpRequest is a JSON-RPC 2.0 request used by the Model Context Protocol.
type mcpRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

// mcpResponse is a JSON-RPC 2.0 response.
type mcpResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      interface{}     `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *mcpError       `json:"error,omitempty"`
}

type mcpError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// mcpToolsListResult is the response shape from tools/list.
type mcpToolsListResult struct {
	Tools []core.MCPTool `json:"tools"`
}

// MCPAdapter discovers and executes tools on Model Context Protocol servers.
type MCPAdapter struct {
	client  *http.Client
	timeout time.Duration
}

// NewMCPAdapter creates an MCPAdapter.
func NewMCPAdapter(timeout time.Duration) *MCPAdapter {
	return &MCPAdapter{
		client:  &http.Client{Timeout: timeout},
		timeout: timeout,
	}
}

// Discover calls tools/list on the MCP server and returns the discovered tools.
func (a *MCPAdapter) Discover(ctx context.Context, serverURL string) ([]*sdk.Tool, error) {
	req := mcpRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "tools/list",
	}

	var resp mcpResponse
	if err := a.call(ctx, serverURL, req, &resp); err != nil {
		return nil, fmt.Errorf("calling tools/list: %w", err)
	}
	if resp.Error != nil {
		return nil, fmt.Errorf("MCP error %d: %s", resp.Error.Code, resp.Error.Message)
	}

	var listResult mcpToolsListResult
	if err := json.Unmarshal(resp.Result, &listResult); err != nil {
		return nil, fmt.Errorf("parsing tools/list response: %w", err)
	}

	manifest := core.MCPManifest{
		Tools: listResult.Tools,
	}
	manifestBytes, err := json.Marshal(manifest)
	if err != nil {
		return nil, err
	}

	return core.ParseMCPManifest(manifestBytes, serverURL)
}

// Execute issues a tools/call request to the MCP server.
func (a *MCPAdapter) Execute(ctx context.Context, serverURL string, call *sdk.ToolCall) (*sdk.ToolResult, error) {
	start := time.Now()

	req := mcpRequest{
		JSONRPC: "2.0",
		ID:      call.ID,
		Method:  "tools/call",
		Params: map[string]interface{}{
			"name":      call.ToolName,
			"arguments": call.Arguments,
		},
	}

	var resp mcpResponse
	if err := a.call(ctx, serverURL, req, &resp); err != nil {
		return nil, err
	}

	duration := time.Since(start)

	if resp.Error != nil {
		return &sdk.ToolResult{
			ID:        core.NewToolCall(call.ToolID, call.ToolName, nil).ID,
			CallID:    call.ID,
			Success:   false,
			Error:     fmt.Sprintf("MCP error %d: %s", resp.Error.Code, resp.Error.Message),
			Duration:  duration.Milliseconds(),
			Timestamp: time.Now(),
		}, nil
	}

	var data interface{}
	if err := json.Unmarshal(resp.Result, &data); err != nil {
		data = string(resp.Result)
	}

	return &sdk.ToolResult{
		ID:        fmt.Sprintf("res_%d", time.Now().UnixNano()),
		CallID:    call.ID,
		Success:   true,
		Data:      data,
		Duration:  duration.Milliseconds(),
		Timestamp: time.Now(),
	}, nil
}

func (a *MCPAdapter) call(ctx context.Context, url string, reqBody interface{}, out *mcpResponse) error {
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("marshalling request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	resp, err := a.client.Do(httpReq)
	if err != nil {
		return fmt.Errorf("HTTP request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	if err != nil {
		return fmt.Errorf("reading response: %w", err)
	}

	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("parsing JSON-RPC response: %w", err)
	}
	return nil
}
