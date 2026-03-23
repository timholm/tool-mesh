# tool-mesh

**Language:** Go
**Source:** https://arxiv.org/abs/2507.10593
**Estimated lines:** 5500

## Problem

AI application teams waste 60-80% of development time integrating external tools with LLMs across different APIs (OpenAI, Claude, Gemini, local models), protocols (MCP, OpenAPI, REST), and deployment environments (cloud, on-prem, edge). Each integration requires custom code, schema validation, error handling, and testing.

## Solution

Tool Mesh is a distributed tool orchestration platform that sits between your LLM application and external tools/APIs. It provides: (1) a protocol-agnostic SDK that auto-discovers and normalizes tool schemas from any source (OpenAPI, MCP, REST, custom), (2) a lightweight edge daemon (single Go binary) that runs locally or in your VPC with zero external dependencies, (3) intelligent tool routing and fallback logic with built-in observability/tracing, and (4) a dashboard for managing tool discovery, versioning, and A/B testing which tools your LLM calls.

## Expected Files

["main.go","cmd/daemon/daemon.go","cmd/cli/discover.go","cmd/cli/validate.go","cmd/cli/test.go","internal/core/registry.go","internal/core/executor.go","internal/core/schema_parser.go","internal/protocol/openapi_adapter.go","internal/protocol/mcp_adapter.go","internal/protocol/rest_adapter.go","internal/protocol/anthropic_adapter.go","internal/protocol/openai_adapter.go","internal/routing/router.go","internal/routing/fallback_engine.go","internal/routing/rate_limiter.go","internal/cache/tool_cache.go","internal/observability/tracer.go","internal/observability/metrics.go","internal/storage/sqlite.go","internal/api/grpc_server.go","internal/api/rest_server.go","pkg/sdk/client.go","pkg/sdk/discovery.go","pkg/sdk/types.go","internal/web/dashboard.go","internal/config/loader.go","tests/integration_test.go","tests/schema_test.go","Dockerfile","docker-compose.yml"]
