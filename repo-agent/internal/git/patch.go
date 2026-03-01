package git

import (
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func validateGoSyntax(src string) error {
	fset := token.NewFileSet()
	_, err := parser.ParseFile(fset, "", src, parser.AllErrors)
	return err
}

func ApplyUnifiedDiff(root string, diff string, dryRun bool) error {
	files, err := parseDiff(diff)
	if err != nil {
		return fmt.Errorf("parse error: %w", err)
	}

	for _, f := range files {
		fullPath := filepath.Join(root, f.path)

		data, err := os.ReadFile(fullPath)
		if err != nil {
			return fmt.Errorf("cannot read %s: %w", f.path, err)
		}

		lines := strings.Split(string(data), "\n")
		result, err := applyHunks(lines, f.hunks)
		if err != nil {
			return fmt.Errorf("apply failed for %s: %w", f.path, err)
		}

		newContent := strings.Join(result, "\n")

		// Validate Go syntax before writing
		if strings.HasSuffix(f.path, ".go") {
			if err := validateGoSyntax(newContent); err != nil {
				return fmt.Errorf("result would have invalid Go syntax in %s: %w", f.path, err)
			}
		}

		if !dryRun {
			if err := os.WriteFile(fullPath, []byte(newContent), 0644); err != nil {
				return fmt.Errorf("write failed for %s: %w", f.path, err)
			}
		}
	}
	return nil
}

type hunk struct {
	oldStart int
	lines    []string // lines with +/- / prefix
}

type fileDiff struct {
	path  string
	hunks []hunk
}

func parseDiff(diff string) ([]fileDiff, error) {
	lines := strings.Split(diff, "\n")
	var files []fileDiff
	var cur *fileDiff
	var curHunk *hunk

	for _, line := range lines {
		switch {
		case strings.HasPrefix(line, "--- "):
			// skip
		case strings.HasPrefix(line, "+++ "):
			path := strings.TrimPrefix(line, "+++ ")
			path = strings.TrimPrefix(path, "b/")
			path = strings.TrimSpace(path)
			files = append(files, fileDiff{path: path})
			cur = &files[len(files)-1]
			curHunk = nil

		case strings.HasPrefix(line, "@@ "):
			if cur == nil {
				return nil, fmt.Errorf("@@ before +++ header")
			}
			oldStart, err := parseHunkStart(line)
			if err != nil {
				return nil, err
			}
			cur.hunks = append(cur.hunks, hunk{oldStart: oldStart})
			curHunk = &cur.hunks[len(cur.hunks)-1]

		default:
			if curHunk != nil && len(line) > 0 {
				curHunk.lines = append(curHunk.lines, line)
			}
		}
	}
	return files, nil
}

func parseHunkStart(line string) (int, error) {
	// @@ -oldStart,oldCount +newStart,newCount @@
	parts := strings.Fields(line)
	if len(parts) < 3 {
		return 0, fmt.Errorf("bad @@ line: %s", line)
	}
	old := strings.TrimPrefix(parts[1], "-")
	numStr := strings.SplitN(old, ",", 2)[0]
	n, err := strconv.Atoi(numStr)
	if err != nil {
		return 0, fmt.Errorf("bad hunk start in %q: %w", line, err)
	}
	return n, nil
}

func applyHunks(lines []string, hunks []hunk) ([]string, error) {
	result := make([]string, len(lines))
	copy(result, lines)

	offset := 0
	for _, h := range hunks {
		pos := h.oldStart - 1 + offset // 0-indexed, points to first line of hunk

		// Separate hunk into operations preserving order
		type op struct {
			kind byte // ' ', '+', '-'
			text string
		}
		var ops []op
		for _, l := range h.lines {
			if len(l) == 0 {
				ops = append(ops, op{' ', ""})
				continue
			}
			ops = append(ops, op{l[0], l[1:]})
		}

		// Walk through ops, building new lines
		var newLines []string
		filePos := pos // current position in result

		for _, o := range ops {
			switch o.kind {
			case ' ': // context - keep as-is, advance filePos
				if filePos >= len(result) {
					return nil, fmt.Errorf("context line out of range at file line %d", filePos+1)
				}
				newLines = append(newLines, result[filePos])
				filePos++
			case '-': // remove - skip this line in result, advance filePos
				filePos++
			case '+': // add - insert, don't advance filePos
				newLines = append(newLines, o.text)
			}
		}

		// Count how many original lines were consumed
		consumed := filePos - pos
		// Replace consumed lines with newLines
		before := result[:pos]
		after := result[pos+consumed:]

		result = make([]string, 0, len(before)+len(newLines)+len(after))
		result = append(result, before...)
		result = append(result, newLines...)
		result = append(result, after...)

		offset += len(newLines) - consumed
	}
	return result, nil
}
