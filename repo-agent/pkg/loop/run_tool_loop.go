package loop

import (
	"context"
	"fmt"
	"strings"

	"github.com/adityapainuli/pico-code/repo-agent/pkg/provider"
	"github.com/adityapainuli/pico-code/repo-agent/pkg/tools"
	"github.com/adityapainuli/pico-code/repo-agent/pkg/ui"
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

		toolDefs := config.Registry.ToProviderDefs()
		response, err := config.Provider.Chat(ctx, messages, toolDefs, config.Model, nil)
		if err != nil {
			return nil, fmt.Errorf("LLM call failed: %w", err)
		}

		// Print assistant thinking if any
		if response.Content != "" {
			content := strings.TrimSpace(response.Content)
			// Wrap to 70 chars, indent
			words := strings.Fields(content)
			var line []string
			var lineLen int
			fmt.Printf("  %s", ui.Colordim+ui.ColorGray)
			for _, w := range words {
				if lineLen+len(w)+1 > 70 && lineLen > 0 {
					fmt.Printf("%s\n  ", strings.Join(line, " "))
					line = []string{w}
					lineLen = len(w)
				} else {
					line = append(line, w)
					lineLen += len(w) + 1
				}
			}
			if len(line) > 0 {
				fmt.Printf("%s", strings.Join(line, " "))
			}
			fmt.Printf("%s\n", ui.ColorReset)
		}

		if len(response.ToolCalls) == 0 {
			finalContent = response.Content
			break
		}

		messages = append(messages, provider.Message{
			Role:      "assistant",
			Content:   response.Content,
			ToolCalls: response.ToolCalls,
		})

		for _, tc := range response.ToolCalls {
			result := config.Registry.Execute(ctx, tc.Name, tc.Arguments)

			contentForLLM := result.ForLLM
			if contentForLLM == "" && result.Err != nil {
				contentForLLM = fmt.Sprintf("error: %s", result.Err.Error())
			}
			if contentForLLM == "" {
				contentForLLM = "done"
			}

			messages = append(messages, provider.Message{
				Role:       "tool",
				Content:    contentForLLM,
				ToolCallID: tc.ID,
			})
		}

		if iteration == config.MaxIteration {
			finalContent = response.Content
		}
	}

	return &ToolLoopResult{
		Content:    finalContent,
		Iterations: iteration,
	}, nil
}
