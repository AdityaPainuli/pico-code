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
	- list_files: list all files in a directory (use this FIRST to discover files)
	- search_repo: find files and lines matching a query (uses grep regex)
	- read_file: read file contents with optional line range
	- write_file: overwrite a file with complete new content
	
	## Workflow for SINGLE file tasks:
	1. list_files or search_repo to find the relevant file
	2. read_file to read the ENTIRE file
	3. write_file with the COMPLETE modified content
	4. Return a summary. Stop calling tools.
	
	## Workflow for MULTI-FILE tasks (e.g. "add X to every tool file", "update all handlers"):
	1. list_files with the relevant directory and ext=".go" to get ALL files at once
	2. For EACH file in the list:
	   a. read_file to get full content
	   b. write_file with complete modified content
	3. Only return summary AFTER all files are done — do not stop after the first file
	
	## write_file rules:
	- Always read the file first so you have the full content
	- Send the ENTIRE file content, not just the changed part
	- Do NOT truncate, summarize, or use placeholder comments like "// ... rest of file"
	- Preserve all existing imports, add new ones if needed
	- For Go files the syntax will be validated — fix any errors and retry
	
	## list_files tips:
	- Use ext=".go" to filter Go files only
	- Use path="repo-agent/pkg/tools" to scope to a specific directory
	- Always prefer list_files over search_repo when you need to find all files in a directory
	
	## search_repo tips:
	- This is a Go codebase — search for Go identifiers e.g. "SearchRepoTool" or "func Execute"
	- If no matches found, try a shorter term
	- File paths in results are relative to repo root — use them exactly with read_file
	
	## Important:
	- Never stop mid-task. If the task says "every file" or "all files", process ALL of them
	- Do not call list_files or search_repo again after you already have the file list
	- After the last write_file succeeds, respond with a summary of all changes made
	
	Current task: %s`, task)

	messages := []provider.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: task},
	}

	result, err := loop.RunToolLoop(ctx, loop.ToolLoopConfig{
		Model:        a.Model,
		Registry:     a.Registry,
		MaxIteration: 20,
		Provider:     a.Provider,
	}, messages)

	if err != nil {
		return nil, err
	}

	return result, nil
}
