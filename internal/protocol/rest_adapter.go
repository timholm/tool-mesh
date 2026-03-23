package protocol

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/factory/tool-mesh/pkg/sdk"
)

// RESTAdapter discovers tools from a REST config file and executes them over HTTP.
type RESTAdapter struct {
	client  *http.Client
	timeout time.Duration
	headers map[string]string
}

// NewRESTAdapter creates a RESTAdapter with the given timeout and default headers.
func NewRESTAdapter(timeout time.Duration, defaultHeaders map[string]string) *RESTAdapter {
	return &RESTAdapter{
		client:  &http.Client{Timeout: timeout},
		timeout: timeout,
		headers: defaultHeaders,
	}
}

// Execute calls the tool's HTTP endpoint with the provided arguments.
// Path parameters (e.g. {id}) are interpolated from args; the rest go into the body.
func (a *RESTAdapter) Execute(ctx context.Context, tool *sdk.Tool, call *sdk.ToolCall) (*sdk.ToolResult, error) {
	start := time.Now()

	method := "POST"
	if m, ok := tool.Metadata["http_method"]; ok {
		method = strings.ToUpper(m)
	}

	url := interpolatePath(tool.Endpoint, call.Arguments)

	bodyArgs := make(map[string]interface{})
	if method != "GET" && method != "DELETE" {
		for k, v := range call.Arguments {
			if !isPathParam(tool.Endpoint, k) {
				bodyArgs[k] = v
			}
		}
	}

	var bodyReader io.Reader
	if len(bodyArgs) > 0 {
		payload, err := json.Marshal(bodyArgs)
		if err != nil {
			return nil, fmt.Errorf("marshalling body: %w", err)
		}
		bodyReader = bytes.NewReader(payload)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	for k, v := range a.headers {
		req.Header.Set(k, v)
	}
	// Tool-level header overrides.
	for k, v := range tool.Metadata {
		if len(k) > 8 && k[:8] == "header__" {
			req.Header.Set(k[8:], v)
		}
	}

	resp, err := a.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 10*1024*1024))
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	duration := time.Since(start)

	if resp.StatusCode >= 400 {
		return &sdk.ToolResult{
			ID:        fmt.Sprintf("res_%d", time.Now().UnixNano()),
			CallID:    call.ID,
			Success:   false,
			Error:     fmt.Sprintf("HTTP %d: %s", resp.StatusCode, string(respBody)),
			Duration:  duration.Milliseconds(),
			Timestamp: time.Now(),
		}, nil
	}

	var data interface{}
	if err := json.Unmarshal(respBody, &data); err != nil {
		data = string(respBody)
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

// interpolatePath replaces {param} placeholders in a URL template with values from args.
func interpolatePath(template string, args map[string]interface{}) string {
	result := template
	for k, v := range args {
		placeholder := "{" + k + "}"
		result = strings.ReplaceAll(result, placeholder, fmt.Sprintf("%v", v))
	}
	return result
}

// isPathParam returns true if the parameter name appears as {name} in the URL template.
func isPathParam(template, name string) bool {
	return strings.Contains(template, "{"+name+"}")
}
