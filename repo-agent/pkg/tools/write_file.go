package tools

import (
	"context"
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

type WriteFileTool struct {
	Root string
}

func NewWriteFileTool(root string) *WriteFileTool {
	return &WriteFileTool{Root: root}
}

func (t *WriteFileTool) Name() string { return "write_file" }

func (t *WriteFileTool) Description() string {
	return "Overwrite a file with new content. Read the file first, modify the content, then write the entire file back."
}

func (t *WriteFileTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path": map[string]any{
				"type":        "string",
				"description": "File path relative to repo root",
			},
			"content": map[string]any{
				"type":        "string",
				"description": "Complete new file content",
			},
		},
		"required": []string{"path", "content"},
	}
}

func (t *WriteFileTool) Execute(ctx context.Context, args map[string]any) *ToolResult {
	path, ok := args["path"].(string)
	if !ok || path == "" {
		return &ToolResult{ForLLM: "path required", IsError: true}
	}
	content, ok := args["content"].(string)
	if !ok {
		return &ToolResult{ForLLM: "content required", IsError: true}
	}

	// Security check
	fullPath := filepath.Join(t.Root, path)
	absRoot, _ := filepath.Abs(t.Root)
	absFile, _ := filepath.Abs(fullPath)
	if !strings.HasPrefix(absFile, absRoot) {
		return &ToolResult{ForLLM: "invalid path", IsError: true}
	}

	// Validate Go syntax before writing
	if strings.HasSuffix(path, ".go") {
		fset := token.NewFileSet()
		if _, err := parser.ParseFile(fset, "", content, parser.AllErrors); err != nil {
			return &ToolResult{
				ForLLM:  fmt.Sprintf("Invalid Go syntax, file not written: %v\n\nFix the syntax error and retry write_file with the corrected content.", err),
				IsError: true,
			}
		}
	}

	if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
		return &ToolResult{
			ForLLM:  fmt.Sprintf("Failed to write file: %v", err),
			IsError: true,
			Err:     err,
		}
	}

	return &ToolResult{
		ForLLM:  fmt.Sprintf("Successfully wrote %s", path),
		ForUser: fmt.Sprintf("Successfully wrote %s", path),
	}
}
