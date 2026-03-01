package agents

import (
	"context"
	"fmt"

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

func (a *RepoAgent) Run(ctx context.Context, task string) (*loop.ToolLoopResult, error) {

	systemPrompt := fmt.Sprintf(`You are a repository coding agent working on a Go repository.

You have these tools:
- search_repo: find files and lines matching a query (uses ripgrep regex)
- read_file: read file contents with optional line range  
- apply_patch: apply a unified diff to make changes

## Workflow:
1. search_repo - find the relevant file
2. read_file - read the ENTIRE file  
3. write_file - write back the COMPLETE modified file content
4. After write_file succeeds, return a summary. Stop calling tools.

## write_file rules:
- Always read the file first so you have the full content
- Send the ENTIRE file content, not just the changed part
- Do NOT truncate or summarize unchanged sections
- For Go files, ensure the syntax is valid before writing
- Preserve all existing imports, adding new ones if needed


## Search tips:
- This is a Go codebase - use Go syntax in searches
- Search for struct or func names directly, e.g. "SearchRepoTool" or "func.*Execute"
- If a search returns no matches, try a shorter or different term
- File paths in results are relative to repo root - use them exactly with read_file

## Important:
- If search returns "No matches found", try a different shorter search term

Current task: %s`, task)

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
		return nil, err
	}

	return result, nil
}
