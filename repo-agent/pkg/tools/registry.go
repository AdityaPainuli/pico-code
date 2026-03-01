package tools

import (
	"context"

	"github.com/adityapainuli/pico-code/repo-agent/pkg/provider"
)

type ToolRegistry struct {
	tools map[string]Tool
}

func NewRegistry() *ToolRegistry {
	return &ToolRegistry{tools: map[string]Tool{}}
}

func (r *ToolRegistry) Registry(t Tool) {
	r.tools[t.Name()] = t
}

func (r *ToolRegistry) Execute(ctx context.Context, name string, args map[string]any) *ToolResult {
	t, ok := r.tools[name]
	if !ok {
		return &ToolResult{ForLLM: "Tool not found", IsError: true}
	}
	return t.Execute(ctx, args)
}

func (r *ToolRegistry) ToProviderDefs() []provider.ToolDefinition {
	var defs []provider.ToolDefinition

	for _, t := range r.tools {
		defs = append(defs, provider.ToolDefinition{
			Type: "function",
			Function: provider.ToolFunction{
				Name:        t.Name(),
				Description: t.Description(),
				Parameters:  t.Parameters(),
			},
		})
	}
	return defs
}
