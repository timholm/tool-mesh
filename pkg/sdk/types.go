package sdk

import (
	"fmt"
	"time"
)

// ProtocolType identifies the integration protocol for a tool.
type ProtocolType string

const (
	ProtocolOpenAPI  ProtocolType = "openapi"
	ProtocolMCP      ProtocolType = "mcp"
	ProtocolREST     ProtocolType = "rest"
	ProtocolCustom   ProtocolType = "custom"
)

// JSONSchemaType mirrors JSON Schema primitive types.
type JSONSchemaType string

const (
	SchemaTypeString  JSONSchemaType = "string"
	SchemaTypeNumber  JSONSchemaType = "number"
	SchemaTypeInteger JSONSchemaType = "integer"
	SchemaTypeBoolean JSONSchemaType = "boolean"
	SchemaTypeArray   JSONSchemaType = "array"
	SchemaTypeObject  JSONSchemaType = "object"
	SchemaTypeNull    JSONSchemaType = "null"
)

// SchemaProperty is a recursive JSON Schema node.
type SchemaProperty struct {
	Type        JSONSchemaType              `json:"type,omitempty"`
	Description string                      `json:"description,omitempty"`
	Enum        []interface{}               `json:"enum,omitempty"`
	Default     interface{}                 `json:"default,omitempty"`
	Properties  map[string]*SchemaProperty  `json:"properties,omitempty"`
	Items       *SchemaProperty             `json:"items,omitempty"`
	Required    []string                    `json:"required,omitempty"`
	Minimum     *float64                    `json:"minimum,omitempty"`
	Maximum     *float64                    `json:"maximum,omitempty"`
	MinLength   *int                        `json:"minLength,omitempty"`
	MaxLength   *int                        `json:"maxLength,omitempty"`
	Pattern     string                      `json:"pattern,omitempty"`
	Format      string                      `json:"format,omitempty"`
	AnyOf       []*SchemaProperty           `json:"anyOf,omitempty"`
	OneOf       []*SchemaProperty           `json:"oneOf,omitempty"`
}

// Parameter describes a single input parameter for a tool.
type Parameter struct {
	Name        string          `json:"name"`
	Type        JSONSchemaType  `json:"type"`
	Description string          `json:"description,omitempty"`
	Required    bool            `json:"required"`
	Default     interface{}     `json:"default,omitempty"`
	Enum        []interface{}   `json:"enum,omitempty"`
	Schema      *SchemaProperty `json:"schema,omitempty"`
}

// ToolSchema holds the full input/output specification for a tool.
type ToolSchema struct {
	Parameters  []*Parameter    `json:"parameters"`
	InputSchema *SchemaProperty `json:"input_schema,omitempty"`
	Returns     *SchemaProperty `json:"returns,omitempty"`
}

// Tool is the canonical representation of an external tool registered in the mesh.
type Tool struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Protocol    ProtocolType      `json:"protocol"`
	Version     string            `json:"version"`
	Schema      ToolSchema        `json:"schema"`
	Endpoint    string            `json:"endpoint"`
	Tags        []string          `json:"tags,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// ToolCall represents a single invocation request to a tool.
type ToolCall struct {
	ID        string                 `json:"id"`
	ToolID    string                 `json:"tool_id"`
	ToolName  string                 `json:"tool_name"`
	Arguments map[string]interface{} `json:"arguments"`
	Timestamp time.Time              `json:"timestamp"`
}

// ToolResult carries the outcome of a tool call.
type ToolResult struct {
	ID        string                 `json:"id"`
	CallID    string                 `json:"call_id"`
	Success   bool                   `json:"success"`
	Data      interface{}            `json:"data,omitempty"`
	Error     string                 `json:"error,omitempty"`
	Duration  int64                  `json:"duration_ms"`
	Timestamp time.Time              `json:"timestamp"`
	Metadata  map[string]string      `json:"metadata,omitempty"`
}

// DiscoverySource describes an endpoint to discover tools from.
type DiscoverySource struct {
	URL      string            `json:"url"`
	Protocol ProtocolType      `json:"protocol"`
	Headers  map[string]string `json:"headers,omitempty"`
}

// DiscoveryResult holds tools found during a discovery scan.
type DiscoveryResult struct {
	Source    DiscoverySource `json:"source"`
	Tools     []*Tool         `json:"tools"`
	Errors    []string        `json:"errors,omitempty"`
	Timestamp time.Time       `json:"timestamp"`
}

// ValidationError captures a schema validation failure.
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error on %q: %s", e.Field, e.Message)
}

// ValidationResult holds all validation outcomes for a tool schema.
type ValidationResult struct {
	Valid  bool               `json:"valid"`
	Errors []*ValidationError `json:"errors,omitempty"`
}

// RouteStrategy controls how the router selects executors.
type RouteStrategy string

const (
	RouteRoundRobin RouteStrategy = "round_robin"
	RouteLatency    RouteStrategy = "latency"
	RouteRandom     RouteStrategy = "random"
	RoutePrimary    RouteStrategy = "primary"
)

// OpenAITool is the OpenAI function-calling tool format.
type OpenAITool struct {
	Type     string          `json:"type"`
	Function OpenAIFunction  `json:"function"`
}

// OpenAIFunction holds an OpenAI function definition.
type OpenAIFunction struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  *SchemaProperty `json:"parameters"`
}

// AnthropicTool is the Anthropic tool-use format.
type AnthropicTool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema *SchemaProperty `json:"input_schema"`
}
