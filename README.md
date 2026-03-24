# Tool Mesh

A distributed tool orchestration platform that sits between your LLM application and external tools/APIs.

## What it does

Tool Mesh solves the 60-80% of development time wasted integrating external tools with LLMs across different APIs and protocols. It provides a protocol-agnostic SDK that auto-discovers and normalizes tool schemas from any source (OpenAPI, MCP, REST, Anthropic, OpenAI), intelligent tool routing and fallback logic, and built-in observability for tracing tool calls. Deploy as a lightweight edge daemon (single Go binary) locally or in your VPC with zero external dependencies.

## Install

```bash
go install github.com/timholm/tool-mesh@latest
```

Or import as a library in your Go application:

```bash
go get github.com/timholm/tool-mesh
```

## Usage

### Register a tool

```go
import "github.com/timholm/tool-mesh/pkg/sdk"
import "github.com/timholm/tool-mesh/internal/core"
import "github.com/timholm/tool-mesh/internal/storage"

// Create a registry with SQLite storage
store, _ := storage.NewSQLiteStore("tools.db")
registry, _ := core.NewRegistry(store)

// Define a tool
tool := &sdk.Tool{
  ID:   "weather-api",
  Name: "get_weather",
  Description: "Get weather for a city",
  Protocol: sdk.ProtocolREST,
  Version: "1.0",
  Endpoint: "https://api.weather.example.com/forecast",
  Schema: sdk.ToolSchema{
    Parameters: []*sdk.Parameter{
      {
        Name:        "city",
        Type:        sdk.SchemaTypeString,
        Description: "City name",
        Required:    true,
      },
    },
  },
}

// Register the tool
registry.Register(tool)
```

### Execute a tool call

```go
import "github.com/timholm/tool-mesh/internal/routing"

// Create router and register executor
router := routing.NewRouter(sdk.RouteRoundRobin)
executor := core.NewHTTPExecutor(tool, 5*time.Second)
router.Register(tool, executor)

// Execute a tool call
call := &sdk.ToolCall{
  ID:       "call_1",
  ToolID:   "weather-api",
  ToolName: "get_weather",
  Arguments: map[string]interface{}{
    "city": "San Francisco",
  },
}

result, _ := router.Route(context.Background(), call)
// result.Success, result.Data, result.Duration
```

### Discover tools from OpenAPI

```go
import "github.com/timholm/tool-mesh/internal/protocol"

// Discover tools from OpenAPI spec
adapter := protocol.NewOpenAPIAdapter(5 * time.Second)
tools, _ := adapter.Discover(ctx, "https://api.example.com/openapi.json", "https://api.example.com")

// Register discovered tools
for _, tool := range tools {
  registry.Register(tool)
}
```

### Convert to LLM formats

```go
// Convert to OpenAI function-calling format
openaiTool := &sdk.OpenAITool{
  Type: "function",
  Function: sdk.OpenAIFunction{
    Name:        tool.Name,
    Description: tool.Description,
    Parameters:  tool.Schema.InputSchema,
  },
}

// Convert to Anthropic tool-use format
anthropicTool := &sdk.AnthropicTool{
  Name:        tool.Name,
  Description: tool.Description,
  InputSchema: tool.Schema.InputSchema,
}
```

## API

### Registry

```go
// Register a tool with schema validation
Register(tool *Tool) error

// Retrieve a tool by ID
Get(id string) (*Tool, error)

// Retrieve a tool by name
GetByName(name string) (*Tool, error)

// Remove a tool
Deregister(id string) error

// List tools with optional filtering
List(filter storage.ToolFilter) ([]*Tool, error)

// Search tools by name or description
Search(query string) []*Tool

// Get count of registered tools
Count() int

// Get list of protocols in use
Protocols() []ProtocolType
```

### Router

```go
// Register an executor for a tool
Register(tool *Tool, exec Executor)

// Remove all executors for a tool
Deregister(toolID string)

// Execute a tool call with routing strategy
Route(ctx context.Context, call *ToolCall) (*ToolResult, error)

// Get executors for a tool
Executors(toolID string) []*ExecutorEntry

// Get all registered tool IDs
RegisteredToolIDs() []string
```

### Protocol Adapters

```go
// OpenAPI adapter
Discover(ctx context.Context, specURL, baseEndpoint string) ([]*Tool, error)

// MCP adapter
Discover(ctx context.Context, source DiscoverySource) ([]*Tool, error)

// REST adapter
Discover(ctx context.Context, source DiscoverySource) ([]*Tool, error)
```

### Schema Validation

```go
// Validate a tool's schema
ValidateSchema(tool *Tool) *ValidationResult

// ValidationResult.Valid bool
// ValidationResult.Errors []*ValidationError
```

## Architecture

Tool Mesh is organized into these packages:

- **`pkg/sdk/types.go`** - Core types: Tool, ToolCall, ToolResult, DiscoverySource, ValidationError, routing strategies, protocol types, and LLM format converters (OpenAI, Anthropic)

- **`internal/core/registry.go`** - Registry manages tool lifecycle: registration, lookup, filtering, searching. Maintains in-memory index backed by persistent storage.

- **`internal/core/executor.go`** - HTTPExecutor executes tool calls by validating arguments and making HTTP requests to tool endpoints. Also includes MockExecutor and FailingExecutor for testing.

- **`internal/core/schema_parser.go`** - Parses OpenAPI 3.0 specifications and converts them to Tool definitions and parameters

- **`internal/routing/router.go`** - Routes tool calls to executors using strategies: round-robin, random, primary, or latency-based

- **`internal/routing/fallback_engine.go`** - Implements fallback chains so when primary tools fail, secondary executors are tried

- **`internal/routing/rate_limiter.go`** - Rate limiting per tool or globally to prevent overload

- **`internal/protocol/openapi_adapter.go`** - Discovers tools from OpenAPI 3.0 specs

- **`internal/protocol/mcp_adapter.go`** - Discovers tools from MCP (Model Context Protocol) servers

- **`internal/protocol/rest_adapter.go`** - Discovers tools from REST APIs

- **`internal/protocol/anthropic_adapter.go`** - Converts tools to Anthropic tool-use format and discovers from Anthropic-compatible servers

- **`internal/protocol/openai_adapter.go`** - Converts tools to OpenAI function-calling format and discovers from OpenAI-compatible servers

- **`internal/storage/sqlite.go`** - Persists tool definitions to SQLite database

- **`internal/cache/tool_cache.go`** - In-memory caching layer for discovered tools with TTL

- **`internal/observability/tracer.go`** - Distributed tracing support for tool calls

- **`internal/observability/metrics.go`** - Prometheus metrics: call counts, latencies, success rates

- **`internal/config/loader.go`** - Loads Tool Mesh configuration from files or environment

## References

- [ToolSandbox: A Stateful, Conversational, Interactive Evaluation Benchmark for LLM Tool Use Capabilities](https://arxiv.org/abs/2507.10593) — Research on tool-use evaluation frameworks for LLM applications

## License

MIT
