package gomagi

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/gaqzi/bjornstack/bs/internal/sandbox"
)

// Run runs a command closed off and returns the report it wrote.
type Run func(ctx context.Context, cmd sandbox.Command) ([]byte, error)

// RunError says that gomagi could not run.
type RunError struct {
	// Output is what was written on stderr.
	Output string
}

func (e *RunError) Error() string {
	return "gomagi could not run:\n" + strings.TrimSuffix(e.Output, "\n")
}

// leftOut are gomagi's words for tests it did not run, followed by whose
// they are, a colon and why.
const leftOut = "the survivors did not run with the tests of "

// Report has run run the gomagi at path over the module in dir, on the
// lines that differ from HEAD, and returns its report, and the names, sorted,
// of those whose tests gomagi says it did not run: packages, or "other
// packages". What gomagi prints is not shown. It fails when gomagi does, also
// when a report was written, and then with a RunError.
func Report(ctx context.Context, run Run, path, dir string) (report []byte, notRun []string, err error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return nil, nil, fmt.Errorf("find the cache folder: %w", err)
	}
	buildCache := filepath.Join(cache, "bs-mutate", "go-build")
	modules, err := moduleCache(ctx, dir)
	if err != nil {
		return nil, nil, err
	}

	var stderr strings.Builder
	report, err = run(ctx, sandbox.Command{
		Dir:    dir,
		Stderr: &stderr,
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
	if _, ran := errors.AsType[*sandbox.CommandError](err); ran {
		return nil, nil, &RunError{Output: stderr.String()}
	}
	if err != nil {
		return nil, nil, fmt.Errorf("run gomagi: %w", err)
	}

	return report, namesLeftOut(stderr.String()), nil
}

// namesLeftOut returns whose tests gomagi says in output it did not run, each
// once and sorted.
func namesLeftOut(output string) []string {
	var names []string
	for line := range strings.Lines(output) {
		if _, after, found := strings.Cut(line, leftOut); found {
			name, _, _ := strings.Cut(after, ":")
			names = append(names, name)
		}
	}
	slices.Sort(names)

	return slices.Compact(names)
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
