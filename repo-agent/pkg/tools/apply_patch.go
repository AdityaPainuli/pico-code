package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/adityapainuli/pico-code/repo-agent/internal/git"
)

type ApplyPatchTool struct {
	Root   string
	DryRun bool
}

func NewApplyPatchTool(root string) *ApplyPatchTool {
	return &ApplyPatchTool{
		Root:   root,
		DryRun: false,
	}
}

func (t *ApplyPatchTool) Name() string {
	return "apply_patch"
}

func (t *ApplyPatchTool) Description() string {
	return "Apply a unified diff patch to the repository"
}

func (t *ApplyPatchTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"diff": map[string]any{
				"type":        "string",
				"description": "Unified diff patch",
			},
		},
		"required": []string{"diff"},
	}
}

func (t *ApplyPatchTool) Execute(ctx context.Context, args map[string]any) *ToolResult {
	diff, ok := args["diff"].(string)
	if !ok || strings.TrimSpace(diff) == "" {
		return &ToolResult{
			ForLLM:  "diff required",
			IsError: true,
		}
	}

	if err := git.ApplyUnifiedDiff(t.Root, diff, true); err != nil {
		return &ToolResult{
			ForLLM: fmt.Sprintf(`Patch validation failed: %v

Your diff was:
%s

The diff MUST start with these two lines before any @@ hunk:
--- a/repo-agent/pkg/tools/search_repo.go
+++ b/repo-agent/pkg/tools/search_repo.go

Then the @@ hunk follows. Fix and retry.`, err, diff),
			IsError: true,
			Err:     err,
		}
	}

	if err := git.ApplyUnifiedDiff(t.Root, diff, false); err != nil {
		return &ToolResult{
			ForLLM:  fmt.Sprintf("Patch apply failed: %v", err),
			IsError: true,
			Err:     err,
		}
	}

	return &ToolResult{
		ForLLM:  "Patch applied successfully",
		ForUser: "Patch applied successfully",
		Diff:    diff,
	}
}
