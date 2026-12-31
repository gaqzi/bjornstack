// What bs-mutate lists, how it orders and words it and which statuses it
// takes as caught are tested in internal/listing and internal/gomagi, and
// its arguments in internal/cli. What gomagi mutates and reports is the
// contract test in internal/gomagi. Here is only that the built command
// puts them together.

package test_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/testsetup"
)

// binary is the built bs-mutate, which takes gomagi and bwrap from PATH.
var binary string

// updateGomagi is the built update-gomagi.
var updateGomagi string

// cacheHome is the XDG_CACHE_HOME of every run, so that the runs of the
// tests share one build cache.
var cacheHome string

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) (code int) {
	dir, err := os.MkdirTemp("", "bs-mutate-test")
	if err != nil {
		return setupFailed("make the folder of the binary", err)
	}
	defer func() {
		if err := os.RemoveAll(dir); err != nil {
			code = setupFailed("remove the folder of the binary", err)
		}
	}()
	binary = filepath.Join(dir, "bs-mutate")
	cacheHome = filepath.Join(dir, "cache")
	updateGomagi = filepath.Join(dir, "update-gomagi")
	reviewRetro = filepath.Join(dir, "bs-review-retro")
	build := exec.Command("go", "build", "-o", dir,
		"../../cmd/bs-mutate", "../../cmd/update-gomagi", "../../cmd/bs-review-retro")
	build.Stdout, build.Stderr = os.Stderr, os.Stderr
	if err := build.Run(); err != nil {
		return setupFailed("build the commands", err)
	}

	return m.Run()
}

// setupFailed says on stderr which step of the setup failed, and returns the
// exit code of the tests.
func setupFailed(step string, err error) int {
	fmt.Fprintf(os.Stderr, "setup: %s: %s\n", step, err)

	return 1
}

// newScope makes a repository of the test's own, with a Go module in its
// folder svc whose code and passing tests are committed.
func newScope(t *testing.T) *testsetup.Repo {
	t.Helper()
	repo := testsetup.NewRepo(t)
	repo.Write("svc/go.mod", "module example.com/svc\n\ngo 1.27\n")
	repo.Write("svc/calc/calc.go", testsetup.Calc)
	repo.Write("svc/calc/calc_test.go", testsetup.CalcTest)
	repo.Commit()

	return repo
}

// bsCommand is the built bs-mutate, to run in dir.
func bsCommand(t *testing.T, dir string) *exec.Cmd {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), binary)
	cmd.Dir = dir
	cmd.Env = append(testsetup.Env(t), "XDG_CACHE_HOME="+cacheHome)

	return cmd
}

// bsMutate runs the built bs-mutate in dir and returns its stdout and exit
// code.
func bsMutate(t *testing.T, dir string) (string, int) {
	t.Helper()

	return output(t, bsCommand(t, dir))
}

// output runs a bs-mutate and returns its stdout and exit code.
func output(t *testing.T, cmd *exec.Cmd) (string, int) {
	t.Helper()
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		require.NotNil(t, cmd.ProcessState, "expected bs-mutate to start: %v", err)
		t.Logf("bs-mutate: %v: %s", err, stderr.String())
	}

	return string(out), cmd.ProcessState.ExitCode()
}

func TestMutate_lists_a_changed_line_that_no_test_would_notice(t *testing.T) {
	t.Parallel()
	repo := newScope(t)
	repo.Write("svc/calc/calc.go", `// Package calc grades scores.
package calc

// Grade names a score.
func Grade(score int) string {
	if score > 100 {
		return "over"
	}
	return "pass"
}
`)

	out, code := bsMutate(t, repo.Path("svc"))

	require.Contains(t, out, "calc/calc.go:6\n    if score > 100 {\n      force-conditions: false\n",
		"expected bs-mutate to list the changed condition")
	require.Zero(t, code, "expected bs-mutate to exit 0 when it lists a line")
}

func TestMutate_checks_the_one_package_it_is_given(t *testing.T) {
	t.Parallel()
	repo := newScope(t)
	repo.Write("svc/calc/limit.go", "package calc\n\nfunc Over(score int) bool { return score > 100 }\n")
	repo.Write("svc/other/other.go", "package other\n\nfunc Under(score int) bool { return score < 0 }\n")
	cmd := bsCommand(t, repo.Path("svc"))
	cmd.Args = append(cmd.Args, "./calc")

	out, code := output(t, cmd)

	require.Contains(t, out, "calc/limit.go:3", "expected the package's line to be listed")
	require.NotContains(t, out, "other/", "expected no line of another package")
	require.Zero(t, code, "expected bs-mutate to exit 0")
}

func TestMutate_lists_all_that_changed_since_a_commit(t *testing.T) {
	t.Parallel()
	repo := newScope(t)
	repo.Git("tag", "start")
	repo.Write("svc/calc/limit.go", "package calc\n\nfunc Over(score int) bool { return score > 100 }\n")
	repo.Commit()
	repo.Write("svc/calc/floor.go", "package calc\n\nfunc Under(score int) bool { return score < 0 }\n")
	since := bsCommand(t, repo.Path("svc"))
	since.Args = append(since.Args, "--since", "start")

	out, code := output(t, since)
	withoutIt, _ := bsMutate(t, repo.Path("svc"))

	require.Contains(t, out, "calc/limit.go:3", "expected the committed change since start to be listed")
	require.Contains(t, out, "calc/floor.go:3", "expected the change not committed to be listed")
	require.Zero(t, code, "expected bs-mutate to exit 0")
	require.NotContains(t, withoutIt, "calc/limit.go", "expected no committed line without --since")
	require.Contains(t, withoutIt, "calc/floor.go:3", "expected the change not committed without --since")
}

func TestMutate_says_when_a_change_holds_nothing_to_mutate(t *testing.T) {
	t.Parallel()
	repo := newScope(t)
	repo.Write("svc/calc/calc.go", "// Changed.\n"+testsetup.Calc)

	out, code := bsMutate(t, repo.Path("svc"))

	require.Equal(t, "No changed line of Go to mutate.\n", out, "expected that there was nothing to mutate")
	require.Zero(t, code, "expected bs-mutate to exit 0")
}
