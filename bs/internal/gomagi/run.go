package gomagi

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/gaqzi/bjornstack/bs/internal/sandbox"
)

// Run runs a command closed off and returns the report it wrote.
type Run func(ctx context.Context, cmd sandbox.Command) ([]byte, error)

// Report has run run the gomagi at path over the module in dir, on the
// lines that differ from HEAD, and returns its report. What gomagi prints is
// not shown. It fails when gomagi does, also when a report was written.
func Report(ctx context.Context, run Run, path, dir string) ([]byte, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return nil, fmt.Errorf("find the cache folder: %w", err)
	}
	buildCache := filepath.Join(cache, "bs-mutate", "go-build")
	modules, err := moduleCache(ctx, dir)
	if err != nil {
		return nil, err
	}

	report, err := run(ctx, sandbox.Command{
		Dir: dir,
		Args: func(report string) []string {
			return []string{path, "run", "--diff", "HEAD", "--include-mutators", "all",
				"--exclude-mutators", "detach-contexts,nil-contexts,change-strings", "--output", report, "./..."}
		},
		Read: []string{modules},
		Keep: []string{buildCache},
		Pass: []string{"GOFLAGS", "CGO_ENABLED", "GOEXPERIMENT"},
		// Nothing is downloaded, a module or a newer go.
		Env: []string{"GOCACHE=" + buildCache, "GOMODCACHE=" + modules, "GOPROXY=off", "GOTOOLCHAIN=local"},
	})
	if err != nil {
		return nil, fmt.Errorf("run gomagi: %w", err)
	}

	return report, nil
}

// moduleCache returns the folder go keeps the modules of the one in dir in.
func moduleCache(ctx context.Context, dir string) (string, error) {
	cmd := exec.CommandContext(ctx, "go", "env", "GOMODCACHE")
	cmd.Dir = dir
	// go env is not to download the go that go.mod asks for.
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("ask go for its module cache: %w", err)
	}

	return strings.TrimSuffix(string(out), "\n"), nil
}
