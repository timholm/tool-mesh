# Tool Mesh

## Build & Test

- Build: `make build`
- Test: `make test`
- Language: Go 1.22+

## Architecture

Tool Mesh is a tool orchestration library organized by concern:

**Core** (`internal/core/`):
- `registry.go` - in-memory index (byID, byName) backed by persistent storage. Validates schemas before registration.
- `executor.go` - HTTPExecutor dispatches tool calls via HTTP. Validates required parameters.
- `schema_parser.go` - converts OpenAPI specs to Tool definitions

**Routing** (`internal/routing/`):
- `router.go` - selects executors by strategy (round-robin, random, primary, latency)
- `fallback_engine.go` - retries failed tools with secondary executors
- `rate_limiter.go` - token bucket per-tool and global rate limiting

**Protocols** (`internal/protocol/`):
- `openapi_adapter.go` - discovers tools from OpenAPI 3.0
- `mcp_adapter.go` - discovers tools from MCP servers
- `rest_adapter.go` - discovers tools from REST APIs
- `anthropic_adapter.go` - Anthropic tool-use format converter
- `openai_adapter.go` - OpenAI function-calling format converter

**Supporting**:
- `internal/storage/` - SQLite persistence
- `internal/cache/` - TTL cache for discovered tools
- `internal/observability/` - tracing and metrics
- `internal/config/` - configuration loading
- `pkg/sdk/` - public types and interfaces

## Patterns

**Error handling**: Functions return `(value, error)`. Registry methods validate before persisting. Network errors are wrapped with context.

**Concurrency**: Registry uses RWMutex for index access. Router uses atomic counters for round-robin. All public methods are thread-safe.

**Testing**: MockExecutor captures calls and returns configured responses. FailingExecutor always errors for fallback testing.

**Types**: Tool, ToolCall, ToolResult form the execution pipeline. DiscoverySource/DiscoveryResult for tool scanning. ValidationResult for schema checking.

## Common Tasks

**Add a new protocol adapter**:
- Create `internal/protocol/{protocol}_adapter.go` with `Discover()` and `Execute()` methods
- Implement conversion to internal Tool representation
- Add test coverage in `tests/`
- Update README with example

**Fix discovery bug**:
- Check the protocol adapter's Discover method
- Verify schema parsing in `internal/core/schema_parser.go`
- Review test cases in `tests/schema_test.go`

**Add routing strategy**:
- Update `RouteStrategy` constants in `pkg/sdk/types.go`
- Implement selection logic in `internal/routing/router.go:pick()`
- Add test in `tests/integration_test.go`

**Run tests**: `make test` runs all tests including integration tests
