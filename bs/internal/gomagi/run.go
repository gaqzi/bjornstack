package gomagi

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// Report runs the gomagi at path over the module in dir, on the lines that
// differ from HEAD, and returns its report. What gomagi prints is not
// shown. It fails when gomagi does, also when a report was written.
func Report(ctx context.Context, path, dir string) (report []byte, err error) {
	folder, err := os.MkdirTemp("", "bs-mutate")
	if err != nil {
		return nil, fmt.Errorf("make the report's folder: %w", err)
	}
	defer func() {
		if removeErr := os.RemoveAll(folder); err == nil && removeErr != nil {
			report, err = nil, fmt.Errorf("remove the report's folder: %w", removeErr)
		}
	}()
	output := filepath.Join(folder, "report.json")
	cmd := exec.CommandContext(ctx, path, "run", "--diff", "HEAD", "--include-mutators", "all",
		"--exclude-mutators", "detach-contexts,nil-contexts,change-strings", "--output", output, "./...")
	cmd.Dir = dir
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("run gomagi: %w", err)
	}
	report, err = os.ReadFile(output)
	if err != nil {
		return nil, fmt.Errorf("read gomagi's report: %w", err)
	}

	return report, nil
}
