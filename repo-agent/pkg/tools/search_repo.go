package tools

import (
	"bytes"
	"context"
	"fmt"
	"log"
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
	log.Printf("Executing search with query: %s", query)

	limit := t.Limit
	if l, ok := args["limit"].(int); ok && l > 0 {
		limit = l
	}

	result, err := t.runSearch(query, limit)
	if err != nil {
		log.Printf("Search error: %v", err)
		return &ToolResult{
			ForLLM:  fmt.Sprintf("search error: %v", err),
			IsError: true,
			Err:     err,
		}
	}

	log.Printf("Search completed successfully with %d results", len(strings.Split(result, "\n")))
	return &ToolResult{
		ForLLM:  result,
		ForUser: result,
	}
}

func (t *SearchRepoTool) runSearch(query string, limit int) (string, error) {
	log.Printf("Running search: %s with limit %d", query, limit)
	// Try ripgrep first, fall back to grep
	if _, err := exec.LookPath("rg"); err == nil {
		return t.runRipgrep(query, limit)
	}
	return t.runGrep(query, limit)
}

func (t *SearchRepoTool) runRipgrep(query string, limit int) (string, error) {
	log.Printf("Using ripgrep for query: %s with limit %d", query, limit)
	cmd := exec.Command("rg", "--line-number", "--color=never", "--max-count", fmt.Sprintf("%d", limit), query, t.Root)

	var out, stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return "No matches found", nil
		}
		return "", fmt.Errorf("ripgrep failed: %w, stderr: %s", err, stderr.String())
	}

	return t.formatOutput(out.String(), limit)
}

func (t *SearchRepoTool) runGrep(query string, limit int) (string, error) {
	log.Printf("Using grep for query: %s with limit %d", query, limit)
	cmd := exec.Command("grep", "-rn", "--color=never", query, t.Root)

	var out, stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return "No matches found", nil
		}
		return "", fmt.Errorf("grep failed: %w, stderr: %s", err, stderr.String())
	}

	return t.formatOutput(out.String(), limit)
}

func (t *SearchRepoTool) formatOutput(raw string, limit int) (string, error) {
	lines := strings.Split(raw, "\n")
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

		rel, err := filepath.Rel(t.Root, parts[0])
		if err != nil {
			rel = parts[0]
		}
		formatted = append(formatted, fmt.Sprintf("%s:%s -> %s", rel, parts[1], strings.TrimSpace(parts[2])))
		count++
		if count >= limit {
			break
		}
	}

	if len(formatted) == 0 {
		return "No matches found", nil
	}

	return fmt.Sprintf("Found %d matches:\n%s", len(formatted), strings.Join(formatted, "\n")), nil
}