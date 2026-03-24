package protocol

import (
	"encoding/json"
	"fmt"

	"github.com/timholm/tool-mesh/internal/core"
	"github.com/timholm/tool-mesh/pkg/sdk"
)

// AnthropicAdapter converts tool-mesh tools to/from the Anthropic tool-use format.
type AnthropicAdapter struct{}

// NewAnthropicAdapter creates an AnthropicAdapter.
func NewAnthropicAdapter() *AnthropicAdapter {
	return &AnthropicAdapter{}
}

// ToAnthropicTools converts a slice of Tools to Anthropic format.
func (a *AnthropicAdapter) ToAnthropicTools(tools []*sdk.Tool) []*sdk.AnthropicTool {
	result := make([]*sdk.AnthropicTool, 0, len(tools))
	for _, t := range tools {
		result = append(result, core.NormalizeToAnthropic(t))
	}
	return result
}

// ToAnthropicTool converts a single tool to Anthropic format.
func (a *AnthropicAdapter) ToAnthropicTool(tool *sdk.Tool) *sdk.AnthropicTool {
	return core.NormalizeToAnthropic(tool)
}

// FromAnthropicToolUse converts an Anthropic tool_use content block to a ToolCall.
// Block should have: {"type": "tool_use", "id": "...", "name": "...", "input": {...}}
func (a *AnthropicAdapter) FromAnthropicToolUse(block map[string]interface{}, registry interface {
	GetByName(name string) (*sdk.Tool, error)
}) (*sdk.ToolCall, error) {
	name, _ := block["name"].(string)
	if name == "" {
		return nil, errorf("missing 'name' in Anthropic tool_use block")
	}

	var args map[string]interface{}
	if input, ok := block["input"]; ok {
		switch v := input.(type) {
		case map[string]interface{}:
			args = v
		case string:
			if err := jsonUnmarshalString(v, &args); err != nil {
				return nil, errorf("parsing input: %v", err)
			}
		}
	}
	if args == nil {
		args = map[string]interface{}{}
	}

	tool, err := registry.GetByName(name)
	if err != nil {
		return nil, err
	}

	callID, _ := block["id"].(string)
	if callID == "" {
		callID = core.NewToolCall(tool.ID, name, args).ID
	}

	return &sdk.ToolCall{
		ID:       callID,
		ToolID:   tool.ID,
		ToolName: name,
		Arguments: args,
	}, nil
}

// ToAnthropicToolResult converts a ToolResult to an Anthropic tool_result content block.
func (a *AnthropicAdapter) ToAnthropicToolResult(result *sdk.ToolResult) map[string]interface{} {
	var content interface{}
	if result.Success {
		if result.Data != nil {
			if s, ok := result.Data.(string); ok {
				content = s
			} else {
				b, _ := jsonMarshal(result.Data)
				content = string(b)
			}
		} else {
			content = ""
		}
	} else {
		content = result.Error
	}

	return map[string]interface{}{
		"type":        "tool_result",
		"tool_use_id": result.CallID,
		"content":     content,
		"is_error":    !result.Success,
	}
}

// --- shared helpers across the protocol package ---

func errorf(format string, args ...interface{}) error {
	return fmt.Errorf(format, args...)
}

func jsonUnmarshalString(s string, v interface{}) error {
	return json.Unmarshal([]byte(s), v)
}

func jsonMarshal(v interface{}) ([]byte, error) {
	return json.Marshal(v)
}
