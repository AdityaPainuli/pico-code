package main

import (
	"context"
	"fmt"
	"os"

	"github.com/adityapainuli/pico-code/repo-agent/pkg/agents"
	"github.com/adityapainuli/pico-code/repo-agent/pkg/provider"
	"github.com/adityapainuli/pico-code/repo-agent/pkg/tools"
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("Usage: repo-agent \"your task here\"")
		return
	}

	task := os.Args[1]
	root := "."

	// Create registry
	registry := tools.NewRegistry()
	registry.Registry(tools.NewSearchRepoTool(root))
	registry.Registry(tools.NewReadFileTool(root))
	registry.Registry(tools.NewApplyPatchTool(root))
	registry.Registry(tools.NewWriteFileTool(root))

	var llm provider.LLMProvider
	var model string
	var err error

	useClaude := false

	if useClaude {
		llm, err = provider.NewClaudeProvider()
		model = "claude-3-5-sonnet-20241022"
	} else {
		llm, err = provider.NewOpenAIProvider()
		model = "gpt-4o-mini"
	}

	if err != nil {
		fmt.Println("Provider error:", err)
		return
	}

	if llm == nil {
		fmt.Println("LLM provider is nil")
		return
	}

	repoAgent := agents.NewRepoAgent(registry, llm, model)

	result, err := repoAgent.Run(context.Background(), task)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Iterations:", result.Iterations)
	fmt.Println("Final Output:")
	fmt.Println("------------")
	fmt.Println(result.Content)
	fmt.Println("------------")
}
