package agents

import (
	"context"

	"github.com/adityapainuli/pico-code/repo-agent/pkg/loop"
	"github.com/adityapainuli/pico-code/repo-agent/pkg/provider"
	"github.com/adityapainuli/pico-code/repo-agent/pkg/tools"
)

type RepoAgent struct {
	Registry *tools.ToolRegistry
	Provider provider.LLMProvider
	Model    string
}

func NewRepoAgent(registry *tools.ToolRegistry, provider provider.LLMProvider, model string) *RepoAgent {
	return &RepoAgent{
		Registry: registry,
		Provider: provider,
		Model:    model,
	}
}

func (a *RepoAgent) Run(ctx context.Context, task string) (string, error) {

	systemPrompt := `
You are a repository coding agent.
You can:
- search the repository
- read files
- apply patches
- run tests

Always use tools to inspect files before modifying them.
Generate unified diffs when applying patches.
`

	messages := []provider.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: task},
	}

	result, err := loop.RunToolLoop(ctx, loop.ToolLoopConfig{
		Model:        a.Model,
		Registry:     a.Registry,
		MaxIteration: 8,
		Provider:     a.Provider,
	}, messages)

	if err != nil {
		return "", err
	}

	return result.Content, nil
}
