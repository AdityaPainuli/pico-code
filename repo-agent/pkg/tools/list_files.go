// TODO: a tool should be a struct that has a name, description, and parameters.
// The Execute method should be on the struct.
// The registry should be a map of tool names to tool structs.
// The tool struct should have a method to get the tool's parameters.
package tools

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type ListFilesTool struct {
	Root string
}

func NewListFilesTool(root string) *ListFilesTool {
	return &ListFilesTool{Root: root}
}

func (t *ListFilesTool) Name() string { return "list_files" }

func (t *ListFilesTool) Description() string {
	return "List files in a directory recursively. Use this to discover files before searching or reading."
}

func (t *ListFilesTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path": map[string]any{
				"type":        "string",
				"description": "Directory path relative to repo root. Use '.' for root.",
			},
			"ext": map[string]any{
				"type":        "string",
				"description": "Optional file extension filter e.g. '.go'",
			},
		},
		"required": []string{"path"},
	}
}

func (t *ListFilesTool) Execute(ctx context.Context, args map[string]any) *ToolResult {
	pathArg, _ := args["path"].(string)
	if pathArg == "" {
		pathArg = "."
	}
	ext, _ := args["ext"].(string)

	fullPath := filepath.Join(t.Root, pathArg)
	absRoot, _ := filepath.Abs(t.Root)
	absDir, _ := filepath.Abs(fullPath)
	if !strings.HasPrefix(absDir, absRoot) {
		return &ToolResult{ForLLM: "invalid path", IsError: true}
	}

	var files []string
	err := filepath.Walk(fullPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			// Skip hidden dirs and vendor
			name := info.Name()
			if strings.HasPrefix(name, ".") || name == "vendor" || name == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if ext != "" && !strings.HasSuffix(path, ext) {
			return nil
		}
		rel, _ := filepath.Rel(t.Root, path)
		files = append(files, rel)
		return nil
	})
	if err != nil {
		return &ToolResult{ForLLM: fmt.Sprintf("walk error: %v", err), IsError: true}
	}

	if len(files) == 0 {
		return &ToolResult{ForLLM: "no files found"}
	}

	return &ToolResult{
		ForLLM:  fmt.Sprintf("Found %d files:\n%s", len(files), strings.Join(files, "\n")),
		ForUser: fmt.Sprintf("%d files", len(files)),
	}
}
