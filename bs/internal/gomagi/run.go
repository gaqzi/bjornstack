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

// Target says which packages to check.
type Target struct {
	// Root is the folder of the module, and Dir the folder in it that
	// Packages are read from.
	Root, Dir string
	// Since is the hash of the commit whose lines the work folder is compared
	// with.
	Since string
	// Packages are package patterns as go test takes them; with none, it is
	// the whole module.
	Packages []string
}

// Report has run run the gomagi at path over the packages of target, on the
// lines that differ from its commit, and returns its report, and the names, sorted,
// of those whose tests gomagi says it did not run: packages, or "other
// packages". What gomagi prints is not shown. It fails when gomagi does, also
// when a report was written, and then with a RunError.
func Report(ctx context.Context, run Run, path string, target Target) (report []byte, notRun []string, err error) {
	dir := target.Root
	packages, err := fromRoot(target)
	if err != nil {
		return nil, nil, err
	}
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
			return append([]string{path, "run", "--diff", target.Since, "--include-mutators", "all",
				"--exclude-mutators", "detach-contexts,nil-contexts,change-strings", "--output", report}, packages...)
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

// fromRoot returns the patterns that name at the module's root the packages
// that those of target name in its folder.
func fromRoot(target Target) ([]string, error) {
	if len(target.Packages) == 0 {
		return []string{"./..."}, nil
	}
	// The root has no symbolic links, so the folder is to have none either.
	dir, err := filepath.EvalSymlinks(target.Dir)
	if err != nil {
		return nil, fmt.Errorf("find the folder: %w", err)
	}
	patterns := make([]string, 0, len(target.Packages))
	for _, pattern := range target.Packages {
		// Any other pattern, such as an import path, is the same from every
		// folder of the module.
		if first, _, _ := strings.Cut(pattern, "/"); first == "." || first == ".." {
			below, err := filepath.Rel(target.Root, filepath.Join(dir, pattern))
			if err != nil {
				return nil, fmt.Errorf("read the pattern %s: %w", pattern, err)
			}
			pattern = relative(filepath.ToSlash(below))
		}
		patterns = append(patterns, pattern)
	}

	return patterns, nil
}

// relative returns the clean path below as go reads a path and not an import
// path.
func relative(below string) string {
	if first, _, _ := strings.Cut(below, "/"); first == "." || first == ".." {
		return below
	}

	return "./" + below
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
