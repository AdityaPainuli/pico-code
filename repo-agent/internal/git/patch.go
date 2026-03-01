package git

import (
	"bytes"
	"fmt"
	"os/exec"
)

func ApplyUnifiedDiff(root string, diff string, dryRun bool) error {
	args := []string{"apply"}

	if dryRun {
		args = append(args, "--check")
	}

	cmd := exec.Command("git", args...)
	cmd.Dir = root
	cmd.Stdin = bytes.NewBufferString(diff)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git apply failed: %s", string(output))
	}

	return nil
}
