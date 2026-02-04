package eino

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

// ToolInfo represents tool information
type ToolInfo struct {
	Name        string
	Description string
	Parameters  map[string]interface{}
}

// BaseTool is the base implementation of Eino tool
type BaseTool struct {
	info ToolInfo
	fn   func(ctx context.Context, input map[string]interface{}) (string, error)
}

// Info returns tool info
func (t *BaseTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	// Convert parameters to schema.ParameterInfo
	params := make(map[string]*schema.ParameterInfo)
	for k, v := range t.info.Parameters {
		if paramMap, ok := v.(map[string]interface{}); ok {
			param := &schema.ParameterInfo{}
			if typeStr, ok := paramMap["type"].(string); ok {
				param.Type = schema.String // Use schema.DataType
				_ = typeStr // Avoid unused variable
			}
			if desc, ok := paramMap["description"].(string); ok {
				param.Desc = desc
			}
			params[k] = param
		}
	}
	
	return &schema.ToolInfo{
		Name:        t.info.Name,
		Desc:        t.info.Description,
		ParamsOneOf: schema.NewParamsOneOfByParams(params),
	}, nil
}

// Execute executes the tool
func (t *BaseTool) Execute(ctx context.Context, input string) (string, error) {
	var params map[string]interface{}
	if err := json.Unmarshal([]byte(input), &params); err != nil {
		return "", fmt.Errorf("failed to parse input: %w", err)
	}
	return t.fn(ctx, params)
}

// NewBaseTool creates a new base tool
func NewBaseTool(info ToolInfo, fn func(ctx context.Context, input map[string]interface{}) (string, error)) tool.BaseTool {
	return &BaseTool{
		info: info,
		fn:   fn,
	}
}

// ToolRegistry manages tools
type ToolRegistry struct {
	tools map[string]tool.BaseTool
}

// NewToolRegistry creates a new tool registry
func NewToolRegistry() *ToolRegistry {
	return &ToolRegistry{
		tools: make(map[string]tool.BaseTool),
	}
}

// Register registers a tool
func (r *ToolRegistry) Register(t tool.BaseTool) error {
	info, err := t.Info(context.Background())
	if err != nil {
		return err
	}
	r.tools[info.Name] = t
	return nil
}

// Get gets a tool by name
func (r *ToolRegistry) Get(name string) (tool.BaseTool, bool) {
	t, ok := r.tools[name]
	return t, ok
}

// List lists all tools
func (r *ToolRegistry) List() []tool.BaseTool {
	list := make([]tool.BaseTool, 0, len(r.tools))
	for _, t := range r.tools {
		list = append(list, t)
	}
	return list
}
