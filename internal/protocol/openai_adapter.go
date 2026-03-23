package protocol

import (
	"github.com/factory/tool-mesh/internal/core"
	"github.com/factory/tool-mesh/pkg/sdk"
)

// OpenAIAdapter converts tool-mesh tools to/from the OpenAI function-calling format.
type OpenAIAdapter struct{}

// NewOpenAIAdapter creates an OpenAIAdapter.
func NewOpenAIAdapter() *OpenAIAdapter {
	return &OpenAIAdapter{}
}

// ToOpenAITools converts a slice of tool-mesh Tools to OpenAI tool definitions.
func (a *OpenAIAdapter) ToOpenAITools(tools []*sdk.Tool) []*sdk.OpenAITool {
	result := make([]*sdk.OpenAITool, 0, len(tools))
	for _, t := range tools {
		result = append(result, core.NormalizeToOpenAI(t))
	}
	return result
}

// ToOpenAITool converts a single tool to OpenAI format.
func (a *OpenAIAdapter) ToOpenAITool(tool *sdk.Tool) *sdk.OpenAITool {
	return core.NormalizeToOpenAI(tool)
}

// FromOpenAIToolCall converts an OpenAI tool call result to a tool-mesh ToolCall.
// openaiCall should be of the form:
//
//	{"id": "...", "type": "function", "function": {"name": "...", "arguments": "{...}"}}
func (a *OpenAIAdapter) FromOpenAIToolCall(openaiCall map[string]interface{}, registry interface {
	GetByName(name string) (*sdk.Tool, error)
}) (*sdk.ToolCall, error) {
	fn, ok := openaiCall["function"].(map[string]interface{})
	if !ok {
		return nil, errorf("missing 'function' field in OpenAI tool call")
	}

	name, _ := fn["name"].(string)
	if name == "" {
		return nil, errorf("missing function name in OpenAI tool call")
	}

	var args map[string]interface{}
	switch v := fn["arguments"].(type) {
	case string:
		// OpenAI returns arguments as a JSON string.
		if err := jsonUnmarshalString(v, &args); err != nil {
			return nil, errorf("parsing function arguments: %v", err)
		}
	case map[string]interface{}:
		args = v
	default:
		args = map[string]interface{}{}
	}

	tool, err := registry.GetByName(name)
	if err != nil {
		return nil, err
	}

	callID, _ := openaiCall["id"].(string)
	if callID == "" {
		callID = core.NewToolCall(tool.ID, name, args).ID
	}

	return &sdk.ToolCall{
		ID:        callID,
		ToolID:    tool.ID,
		ToolName:  name,
		Arguments: args,
	}, nil
}

// ToOpenAIToolResult converts a ToolResult to the OpenAI tool message format.
func (a *OpenAIAdapter) ToOpenAIToolResult(result *sdk.ToolResult) map[string]interface{} {
	content := ""
	if result.Success {
		if result.Data != nil {
			if s, ok := result.Data.(string); ok {
				content = s
			} else {
				b, _ := jsonMarshal(result.Data)
				content = string(b)
			}
		}
	} else {
		content = result.Error
	}

	return map[string]interface{}{
		"role":         "tool",
		"tool_call_id": result.CallID,
		"content":      content,
	}
}
