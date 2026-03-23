# Tool Mesh

## Overview

Tool Mesh is a Go library for orchestrating tool calls between LLM applications and external APIs. It auto-discovers tool schemas from different sources (OpenAPI, MCP, REST, etc.), normalizes them into a canonical format, routes calls to appropriate executors with built-in fallback and rate limiting, and provides observability through metrics and tracing. Deploy as an embedded library or a standalone daemon to reduce tool integration effort from 60-80% of development time to a few lines of code.

## Quick Start

```bash
# Build
make build

# Test
make test
```

## Key Files

- `pkg/sdk/types.go` - Public API types: Tool, ToolCall, ToolResult, protocols, routing strategies, LLM format converters
- `internal/core/registry.go` - Tool registry: register, lookup, filter, search with persistent storage backing
- `internal/core/executor.go` - HTTP executor: validates arguments and dispatches tool calls
- `internal/routing/router.go` - Router: selects executors by strategy (round-robin, random, primary, latency)
- `internal/routing/fallback_engine.go` - Fallback: retries with secondary executors on failure
- `internal/routing/rate_limiter.go` - Rate limiting: per-tool and global token bucket
- `internal/protocol/openapi_adapter.go` - Discovers tools from OpenAPI 3.0 specs
- `internal/protocol/mcp_adapter.go` - Discovers tools from MCP servers
- `internal/protocol/rest_adapter.go` - Discovers tools from REST APIs
- `internal/protocol/anthropic_adapter.go` - Anthropic tool format converter
- `internal/protocol/openai_adapter.go` - OpenAI function format converter
- `internal/storage/sqlite.go` - SQLite persistence for tool definitions
- `internal/cache/tool_cache.go` - In-memory TTL cache for discovered tools
- `internal/observability/tracer.go` - Distributed tracing support
- `internal/observability/metrics.go` - Prometheus metrics (call counts, latencies, success rates)
- `internal/config/loader.go` - Configuration from files and environment

## How to Extend

**Add a new protocol**: Create `internal/protocol/{name}_adapter.go` with `Discover(ctx context.Context, source DiscoverySource) ([]*Tool, error)`. Convert external schema format to `Tool` type and update README with example.

**Add routing strategy**: Add constant to `RouteStrategy` in `pkg/sdk/types.go`, implement logic in `internal/routing/router.go:pick()`, test in integration tests.

**Add executor type**: Create executor implementing the `Executor` interface (Execute method) in `internal/core/executor.go`, handle tool-specific dispatch logic.

**Custom fallback logic**: Extend `internal/routing/fallback_engine.go` with new retry strategies or circuit breaker patterns.

**Storage backend**: Implement `storage.Store` interface in new file, update config to select backend.

Follow existing patterns:
- Registry validates before persisting
- Executors return (ToolResult, error)
- Protocol adapters normalize to canonical Tool type
- Thread safety with RWMutex or atomic operations

## Testing

Run all tests: `make test`

Test patterns in `tests/`:
- `schema_test.go` - schema validation and parsing
- `integration_test.go` - end-to-end tool registration, discovery, routing, execution

Add tests for new features:
- Unit tests for new adapters in their packages
- Integration tests for tool discovery → registration → execution flows
- MockExecutor for testing router fallback and rate limiting
- FailingExecutor for testing error handling

Use existing test helpers:
- `core.NewHTTPExecutor()` - create executor for a tool
- `sdk.ToolCall` with Arguments for invoking tools
- `routing.NewRouter()` with strategies for routing tests
