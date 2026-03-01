package tools

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type ReadFileTool struct {
	Root     string
	MaxLines int
}

func NewReadFileTool(root string) *ReadFileTool {
	return &ReadFileTool{
		Root:     root,
		MaxLines: 300,
	}
}

func (t *ReadFileTool) Name() string {
	return "read_file"
}

func (t *ReadFileTool) Description() string {
	return "Read a file from the repository with optional line range"
}

func (t *ReadFileTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path": map[string]any{
				"type":        "string",
				"description": "File path relative to repo root",
			},
			"start": map[string]any{
				"type":        "integer",
				"description": "Optional start line",
			},
			"end": map[string]any{
				"type":        "integer",
				"description": "Optional end line",
			},
		},
		"required": []string{"path"},
	}
}

func (t *ReadFileTool) Execute(ctx context.Context, args map[string]any) *ToolResult {
	pathArg, ok := args["path"].(string)
	if !ok || pathArg == "" {
		return &ToolResult{ForLLM: "path required", IsError: true}
	}
	start := 1
	if s, ok := args["start"].(int); ok && s > 0 {
		start = s
	}

	end := start + t.MaxLines
	if e, ok := args["end"].(int); ok && e > start {
		end = e
	}

	fullPath := filepath.Join(t.Root, pathArg)

	absRoot, _ := filepath.Abs(t.Root)
	absFile, _ := filepath.Abs(fullPath)
	if !strings.HasPrefix(absFile, absRoot) {
		return &ToolResult{ForLLM: "invalid path", IsError: true}
	}

	file, err := os.Open(fullPath)
	if err != nil {
		return &ToolResult{
			ForLLM:  fmt.Sprintf("Failed to open file: %v", err),
			IsError: true,
			Err:     err,
		}
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var lines []string
	lineNum := 1

	for scanner.Scan() {
		if lineNum >= start && lineNum <= end {
			lines = append(lines, fmt.Sprintf("%4d | %s", lineNum, scanner.Text()))
		}
		lineNum++

		if lineNum > end {
			break
		}
	}

	if len(lines) == 0 {
		return &ToolResult{ForLLM: "No content found"}
	}

	content := fmt.Sprintf("File: %s (lines %d-%d)\n\n%s", pathArg, start, end, strings.Join(lines, "\n"))

	return &ToolResult{
		ForLLM:  content,
		ForUser: content,
	}

}
