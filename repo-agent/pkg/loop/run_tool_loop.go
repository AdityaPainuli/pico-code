package loop

import (
	"context"
	"fmt"

	"github.com/adityapainuli/pico-code/repo-agent/pkg/provider"
	"github.com/adityapainuli/pico-code/repo-agent/pkg/tools"
)

type ToolLoopConfig struct {
	Provider     provider.LLMProvider
	Model        string
	Registry     *tools.ToolRegistry
	MaxIteration int
}

type ToolLoopResult struct {
	Content    string
	Iterations int
}

func RunToolLoop(ctx context.Context, config ToolLoopConfig, messages []provider.Message) (*ToolLoopResult, error) {
	iteration := 0
	var finalContent string

	if config.Provider == nil {
		return nil, fmt.Errorf("provider is nil")
	}

	if config.Registry == nil {
		return nil, fmt.Errorf("registry is nil")
	}

	for iteration < config.MaxIteration {
		iteration++
		// Build tool definations for LLM
		toolDefs := config.Registry.ToProviderDefs()
		// Call LLM
		response, err := config.Provider.Chat(ctx, messages, toolDefs, config.Model, nil)
		if err != nil {
			return nil, fmt.Errorf("LLM call failed: %w", err)
		}
		// If no tool calls -> done
		if len(response.ToolCalls) == 0 {
			finalContent = response.Content
			break
		}

		fmt.Println("LLM response content:", response.Content)
		fmt.Println("Tool calls:", len(response.ToolCalls), "Tool calls name:", response.ToolCalls[0].Name)
		// Append assistant message
		messages = append(messages, provider.Message{
			Role:      "assistant",
			Content:   response.Content,
			ToolCalls: response.ToolCalls,
		})
		// executing each tool calls
		for _, tc := range response.ToolCalls {
			args := tc.Arguments
			result := config.Registry.Execute(ctx, tc.Name, args)

			contentForLLM := result.ForLLM
			if contentForLLM == "" && result.Err != nil {
				contentForLLM = result.Err.Error()
			}

			if contentForLLM == "" {
				contentForLLM = "tool executed successfully with no output"
			}

			fmt.Printf("Tool %s result being sent to LLM: %q\n", tc.Name, contentForLLM)

			messages = append(messages, provider.Message{
				Role:       "tool",
				Content:    contentForLLM,
				ToolCallID: tc.ID,
			})
		}
	}

	return &ToolLoopResult{
		Content:    finalContent,
		Iterations: iteration,
	}, nil
}
