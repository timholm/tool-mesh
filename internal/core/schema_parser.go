package core

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/timholm/tool-mesh/pkg/sdk"
)

// OpenAPISpec is a minimal subset of OpenAPI 3.0 used for tool extraction.
type OpenAPISpec struct {
	OpenAPI string                    `json:"openapi"`
	Info    OpenAPIInfo               `json:"info"`
	Paths   map[string]OpenAPIPathItem `json:"paths"`
	Components OpenAPIComponents      `json:"components"`
}

type OpenAPIInfo struct {
	Title   string `json:"title"`
	Version string `json:"version"`
}

type OpenAPIPathItem struct {
	Get    *OpenAPIOperation `json:"get,omitempty"`
	Post   *OpenAPIOperation `json:"post,omitempty"`
	Put    *OpenAPIOperation `json:"put,omitempty"`
	Delete *OpenAPIOperation `json:"delete,omitempty"`
	Patch  *OpenAPIOperation `json:"patch,omitempty"`
}

type OpenAPIOperation struct {
	OperationID string                 `json:"operationId"`
	Summary     string                 `json:"summary"`
	Description string                 `json:"description"`
	Parameters  []OpenAPIParameter     `json:"parameters"`
	RequestBody *OpenAPIRequestBody    `json:"requestBody,omitempty"`
	Tags        []string               `json:"tags"`
}

type OpenAPIParameter struct {
	Name        string          `json:"name"`
	In          string          `json:"in"`
	Description string          `json:"description"`
	Required    bool            `json:"required"`
	Schema      *sdk.SchemaProperty `json:"schema,omitempty"`
}

type OpenAPIRequestBody struct {
	Required bool                        `json:"required"`
	Content  map[string]OpenAPIMediaType `json:"content"`
}

type OpenAPIMediaType struct {
	Schema *sdk.SchemaProperty `json:"schema"`
}

type OpenAPIComponents struct {
	Schemas map[string]*sdk.SchemaProperty `json:"schemas"`
}

// ParseOpenAPI parses an OpenAPI 3.0 spec and extracts tools from each operation.
func ParseOpenAPI(specBytes []byte, baseEndpoint string) ([]*sdk.Tool, error) {
	var spec OpenAPISpec
	if err := json.Unmarshal(specBytes, &spec); err != nil {
		return nil, fmt.Errorf("parsing OpenAPI spec: %w", err)
	}

	var tools []*sdk.Tool
	now := time.Now()

	for path, pathItem := range spec.Paths {
		ops := map[string]*OpenAPIOperation{
			"GET":    pathItem.Get,
			"POST":   pathItem.Post,
			"PUT":    pathItem.Put,
			"DELETE": pathItem.Delete,
			"PATCH":  pathItem.Patch,
		}
		for method, op := range ops {
			if op == nil {
				continue
			}

			name := op.OperationID
			if name == "" {
				name = methodPathToName(method, path)
			}

			description := op.Description
			if description == "" {
				description = op.Summary
			}

			params := make([]*sdk.Parameter, 0, len(op.Parameters))
			for _, p := range op.Parameters {
				param := &sdk.Parameter{
					Name:        p.Name,
					Description: p.Description,
					Required:    p.Required,
					Schema:      p.Schema,
				}
				if p.Schema != nil {
					param.Type = p.Schema.Type
					param.Enum = p.Schema.Enum
					param.Default = p.Schema.Default
				}
				params = append(params, param)
			}

			var inputSchema *sdk.SchemaProperty
			if op.RequestBody != nil {
				for _, media := range op.RequestBody.Content {
					if media.Schema != nil {
						inputSchema = media.Schema
						if op.RequestBody.Required {
							for _, p := range params {
								_ = p
							}
						}
					}
					break
				}
			}

			tool := &sdk.Tool{
				ID:          fmt.Sprintf("%s_%s_%s", spec.Info.Title, method, sanitizeName(name)),
				Name:        name,
				Description: description,
				Protocol:    sdk.ProtocolOpenAPI,
				Version:     spec.Info.Version,
				Endpoint:    baseEndpoint + path,
				Tags:        op.Tags,
				Schema: sdk.ToolSchema{
					Parameters:  params,
					InputSchema: inputSchema,
				},
				Metadata: map[string]string{
					"http_method": method,
					"path":        path,
					"source":      "openapi",
				},
				CreatedAt: now,
				UpdatedAt: now,
			}
			tools = append(tools, tool)
		}
	}

	return tools, nil
}

// MCPManifest represents a Model Context Protocol server manifest.
type MCPManifest struct {
	Name    string    `json:"name"`
	Version string    `json:"version"`
	Tools   []MCPTool `json:"tools"`
}

// MCPTool is a single tool entry in an MCP manifest.
type MCPTool struct {
	Name        string              `json:"name"`
	Description string              `json:"description"`
	InputSchema *sdk.SchemaProperty `json:"inputSchema"`
}

// ParseMCPManifest parses an MCP server manifest and extracts tools.
func ParseMCPManifest(manifestBytes []byte, endpoint string) ([]*sdk.Tool, error) {
	var manifest MCPManifest
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		return nil, fmt.Errorf("parsing MCP manifest: %w", err)
	}

	now := time.Now()
	tools := make([]*sdk.Tool, 0, len(manifest.Tools))

	for _, mt := range manifest.Tools {
		params := schemaToParameters(mt.InputSchema)
		tool := &sdk.Tool{
			ID:          fmt.Sprintf("%s_%s", manifest.Name, sanitizeName(mt.Name)),
			Name:        mt.Name,
			Description: mt.Description,
			Protocol:    sdk.ProtocolMCP,
			Version:     manifest.Version,
			Endpoint:    endpoint,
			Schema: sdk.ToolSchema{
				Parameters:  params,
				InputSchema: mt.InputSchema,
			},
			Metadata: map[string]string{
				"source":       "mcp",
				"server_name":  manifest.Name,
			},
			CreatedAt: now,
			UpdatedAt: now,
		}
		tools = append(tools, tool)
	}

	return tools, nil
}

// RESTConfig describes REST endpoints in a simple declarative format.
type RESTConfig struct {
	BaseURL   string         `json:"base_url"`
	Version   string         `json:"version"`
	Endpoints []RESTEndpoint `json:"endpoints"`
}

// RESTEndpoint describes a single REST endpoint as a tool.
type RESTEndpoint struct {
	Name        string                `json:"name"`
	Method      string                `json:"method"`
	Path        string                `json:"path"`
	Description string                `json:"description"`
	Parameters  []*sdk.Parameter      `json:"parameters"`
	Tags        []string              `json:"tags"`
}

// ParseRESTConfig parses a REST endpoint configuration into tools.
func ParseRESTConfig(configBytes []byte) ([]*sdk.Tool, error) {
	var cfg RESTConfig
	if err := json.Unmarshal(configBytes, &cfg); err != nil {
		return nil, fmt.Errorf("parsing REST config: %w", err)
	}

	now := time.Now()
	tools := make([]*sdk.Tool, 0, len(cfg.Endpoints))

	for _, ep := range cfg.Endpoints {
		tool := &sdk.Tool{
			ID:          sanitizeName(ep.Name),
			Name:        ep.Name,
			Description: ep.Description,
			Protocol:    sdk.ProtocolREST,
			Version:     cfg.Version,
			Endpoint:    cfg.BaseURL + ep.Path,
			Tags:        ep.Tags,
			Schema: sdk.ToolSchema{
				Parameters: ep.Parameters,
			},
			Metadata: map[string]string{
				"http_method": ep.Method,
				"path":        ep.Path,
				"source":      "rest",
			},
			CreatedAt: now,
			UpdatedAt: now,
		}
		tools = append(tools, tool)
	}

	return tools, nil
}

// ValidateSchema checks that a tool's schema is well-formed.
func ValidateSchema(tool *sdk.Tool) *sdk.ValidationResult {
	result := &sdk.ValidationResult{Valid: true}

	if tool.Name == "" {
		result.Errors = append(result.Errors, &sdk.ValidationError{
			Field:   "name",
			Message: "tool name is required",
		})
	}

	if tool.Endpoint == "" {
		result.Errors = append(result.Errors, &sdk.ValidationError{
			Field:   "endpoint",
			Message: "tool endpoint is required",
		})
	}

	validProtocols := map[sdk.ProtocolType]bool{
		sdk.ProtocolOpenAPI: true,
		sdk.ProtocolMCP:     true,
		sdk.ProtocolREST:    true,
		sdk.ProtocolCustom:  true,
	}
	if !validProtocols[tool.Protocol] {
		result.Errors = append(result.Errors, &sdk.ValidationError{
			Field:   "protocol",
			Message: fmt.Sprintf("unsupported protocol %q", tool.Protocol),
		})
	}

	for i, param := range tool.Schema.Parameters {
		if param.Name == "" {
			result.Errors = append(result.Errors, &sdk.ValidationError{
				Field:   fmt.Sprintf("schema.parameters[%d].name", i),
				Message: "parameter name is required",
			})
		}
		if param.Type != "" {
			validTypes := map[sdk.JSONSchemaType]bool{
				sdk.SchemaTypeString:  true,
				sdk.SchemaTypeNumber:  true,
				sdk.SchemaTypeInteger: true,
				sdk.SchemaTypeBoolean: true,
				sdk.SchemaTypeArray:   true,
				sdk.SchemaTypeObject:  true,
				sdk.SchemaTypeNull:    true,
			}
			if !validTypes[param.Type] {
				result.Errors = append(result.Errors, &sdk.ValidationError{
					Field:   fmt.Sprintf("schema.parameters[%d].type", i),
					Message: fmt.Sprintf("unknown type %q", param.Type),
				})
			}
		}
	}

	if len(result.Errors) > 0 {
		result.Valid = false
	}
	return result
}

// NormalizeToOpenAI converts a Tool's schema to OpenAI function-calling format.
func NormalizeToOpenAI(tool *sdk.Tool) *sdk.OpenAITool {
	props := map[string]*sdk.SchemaProperty{}
	required := []string{}

	if tool.Schema.InputSchema != nil && tool.Schema.InputSchema.Properties != nil {
		props = tool.Schema.InputSchema.Properties
		required = tool.Schema.InputSchema.Required
	} else {
		for _, p := range tool.Schema.Parameters {
			schema := p.Schema
			if schema == nil {
				schema = &sdk.SchemaProperty{
					Type:        p.Type,
					Description: p.Description,
					Enum:        p.Enum,
					Default:     p.Default,
				}
			}
			props[p.Name] = schema
			if p.Required {
				required = append(required, p.Name)
			}
		}
	}

	return &sdk.OpenAITool{
		Type: "function",
		Function: sdk.OpenAIFunction{
			Name:        tool.Name,
			Description: tool.Description,
			Parameters: &sdk.SchemaProperty{
				Type:       sdk.SchemaTypeObject,
				Properties: props,
				Required:   required,
			},
		},
	}
}

// NormalizeToAnthropic converts a Tool to Anthropic tool-use format.
func NormalizeToAnthropic(tool *sdk.Tool) *sdk.AnthropicTool {
	props := map[string]*sdk.SchemaProperty{}
	required := []string{}

	if tool.Schema.InputSchema != nil && tool.Schema.InputSchema.Properties != nil {
		props = tool.Schema.InputSchema.Properties
		required = tool.Schema.InputSchema.Required
	} else {
		for _, p := range tool.Schema.Parameters {
			schema := p.Schema
			if schema == nil {
				schema = &sdk.SchemaProperty{
					Type:        p.Type,
					Description: p.Description,
					Enum:        p.Enum,
					Default:     p.Default,
				}
			}
			props[p.Name] = schema
			if p.Required {
				required = append(required, p.Name)
			}
		}
	}

	return &sdk.AnthropicTool{
		Name:        tool.Name,
		Description: tool.Description,
		InputSchema: &sdk.SchemaProperty{
			Type:       sdk.SchemaTypeObject,
			Properties: props,
			Required:   required,
		},
	}
}

// schemaToParameters flattens a JSON Schema object into a Parameter slice.
func schemaToParameters(schema *sdk.SchemaProperty) []*sdk.Parameter {
	if schema == nil || schema.Properties == nil {
		return nil
	}

	required := map[string]bool{}
	for _, r := range schema.Required {
		required[r] = true
	}

	params := make([]*sdk.Parameter, 0, len(schema.Properties))
	for name, prop := range schema.Properties {
		params = append(params, &sdk.Parameter{
			Name:        name,
			Type:        prop.Type,
			Description: prop.Description,
			Required:    required[name],
			Enum:        prop.Enum,
			Default:     prop.Default,
			Schema:      prop,
		})
	}
	return params
}

// methodPathToName derives an operation name from the HTTP method and path.
func methodPathToName(method, path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	cleaned := make([]string, 0, len(parts)+1)
	cleaned = append(cleaned, strings.ToLower(method))
	for _, p := range parts {
		if strings.HasPrefix(p, "{") {
			continue
		}
		cleaned = append(cleaned, p)
	}
	return strings.Join(cleaned, "_")
}

// sanitizeName replaces non-alphanumeric characters with underscores.
func sanitizeName(name string) string {
	var b strings.Builder
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else {
			b.WriteRune('_')
		}
	}
	return b.String()
}
