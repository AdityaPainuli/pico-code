package tools

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

type SearchRepoTool struct {
	Root  string
	Limit int
}

func NewSearchRepoTool(root string) *SearchRepoTool {
	return &SearchRepoTool{
		Root:  root,
		Limit: 20,
	}
}

func (t *SearchRepoTool) Name() string {
	return "search_repo"
}

func (t *SearchRepoTool) Description() string {
	return "Search repository for text and return matching lines with file paths"
}

func (t *SearchRepoTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"query": map[string]any{
				"type":        "string",
				"description": "Search query",
			},
			"limit": map[string]any{
				"type":        "integer",
				"description": "Max number of results",
			},
		},
		"required": []string{"query"},
	}
}

func (t *SearchRepoTool) Execute(ctx context.Context, args map[string]any) *ToolResult {
	query, ok := args["query"].(string)
	if !ok || query == "" {
		return &ToolResult{ForLLM: "query required", IsError: true}
	}

	limit := t.Limit
	if l, ok := args["limit"].(int); ok && l > 0 {
		limit = l
	}

	result, err := t.runRipgrep(query, limit)
	if err != nil {
		return &ToolResult{
			ForLLM:  fmt.Sprintf("search error: %v", err),
			IsError: true,
			Err:     err,
		}
	}

	return &ToolResult{
		ForLLM:  result,
		ForUser: result,
	}

}

func (t *SearchRepoTool) runRipgrep(query string, limit int) (string, error) {
	cmd := exec.Command("rg", "--line-number", "--color=never", "--max-count", fmt.Sprintf("%d", limit), query, t.Root)

	var out bytes.Buffer
	cmd.Stdout = &out

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("ripgrep failed: %w", err)
	}

	lines := strings.Split(out.String(), "\n")
	var formatted []string

	count := 0
	for _, l := range lines {
		if l == "" {
			continue
		}
		parts := strings.SplitN(l, ":", 3)
		if len(parts) < 3 {
			continue
		}

		rel, _ := filepath.Rel(t.Root, parts[0])
		line := fmt.Sprintf("%s:%s -> %s", rel, parts[1], parts[2])

		formatted = append(formatted, line)
		count++

		if count >= limit {
			break
		}
	}

	if len(formatted) == 0 {
		return "No matches found", nil
	}

	return fmt.Sprintf("Found %d matches: \n%s", len(formatted), strings.Join(formatted, "\n")), nil
}
