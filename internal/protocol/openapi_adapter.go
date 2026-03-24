// Package protocol contains adapters for different tool integration protocols.
package protocol

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/timholm/tool-mesh/internal/core"
	"github.com/timholm/tool-mesh/pkg/sdk"
)

// OpenAPIAdapter discovers and executes tools defined by OpenAPI 3.0 specifications.
type OpenAPIAdapter struct {
	client  *http.Client
	timeout time.Duration
}

// NewOpenAPIAdapter creates an OpenAPIAdapter with the given HTTP timeout.
func NewOpenAPIAdapter(timeout time.Duration) *OpenAPIAdapter {
	return &OpenAPIAdapter{
		client:  &http.Client{Timeout: timeout},
		timeout: timeout,
	}
}

// Discover fetches an OpenAPI spec from specURL and returns the tools it defines.
func (a *OpenAPIAdapter) Discover(ctx context.Context, specURL, baseEndpoint string) ([]*sdk.Tool, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", specURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating spec request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := a.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching spec from %q: %w", specURL, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 5*1024*1024))
	if err != nil {
		return nil, fmt.Errorf("reading spec body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("spec endpoint returned %d", resp.StatusCode)
	}

	tools, err := core.ParseOpenAPI(body, baseEndpoint)
	if err != nil {
		return nil, fmt.Errorf("parsing OpenAPI spec: %w", err)
	}

	return tools, nil
}

// DiscoverFromBytes parses an in-memory OpenAPI spec byte slice.
func (a *OpenAPIAdapter) DiscoverFromBytes(specBytes []byte, baseEndpoint string) ([]*sdk.Tool, error) {
	return core.ParseOpenAPI(specBytes, baseEndpoint)
}

// CreateExecutor returns an HTTPExecutor for the given tool.
func (a *OpenAPIAdapter) CreateExecutor(tool *sdk.Tool) *core.HTTPExecutor {
	return core.NewHTTPExecutor(tool, a.timeout)
}

// openAPIServerInfo holds minimal server information extracted from a spec.
type openAPIServerInfo struct {
	URL         string `json:"url"`
	Description string `json:"description,omitempty"`
}

// ExtractServers parses the servers array from an OpenAPI spec and returns base URLs.
func ExtractServers(specBytes []byte) ([]string, error) {
	var raw struct {
		Servers []openAPIServerInfo `json:"servers"`
	}
	if err := json.Unmarshal(specBytes, &raw); err != nil {
		return nil, fmt.Errorf("parsing servers: %w", err)
	}
	urls := make([]string, 0, len(raw.Servers))
	for _, s := range raw.Servers {
		if s.URL != "" {
			urls = append(urls, s.URL)
		}
	}
	return urls, nil
}
