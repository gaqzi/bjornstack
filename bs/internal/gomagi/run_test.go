package gomagi_test

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/gomagi"
	"github.com/gaqzi/bjornstack/bs/internal/sandbox"
)

func TestReport_has_gomagi_run_over_the_module_and_returns_its_report(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	buildCache := filepath.Join(cache, "bs-mutate", "go-build")
	modules := t.TempDir()
	t.Setenv("GOMODCACHE", modules)
	module := t.TempDir()
	var ran sandbox.Command
	run := func(_ context.Context, cmd sandbox.Command) ([]byte, error) {
		ran = cmd

		return []byte("the report"), nil
	}

	report, notRun, err := gomagi.Report(t.Context(), run, "/pinned/gomagi", module)

	require.NoError(t, err)
	require.Empty(t, notRun, "expected no tests to have been left out")
	require.Equal(t, "the report", string(report), "expected the report of the run")
	require.Equal(t, []string{
		"/pinned/gomagi", "run", "--diff", "HEAD", "--include-mutators", "all",
		"--exclude-mutators", "detach-contexts,nil-contexts,change-strings",
		"--output", "/out/report.json", "./...",
	}, ran.Args("/out/report.json"), "expected gomagi to be run so")
	require.Equal(t, module, ran.Dir, "expected it to run in the module")
	require.Equal(t, []string{modules}, ran.Read, "expected the module cache to be readable")
	require.Equal(t, []string{buildCache}, ran.Keep, "expected the build cache to be kept")
	require.Equal(t, []string{"GOFLAGS", "CGO_ENABLED", "GOEXPERIMENT"}, ran.Pass, "expected go's settings to be passed on")
	require.Equal(t, []string{
		"GOCACHE=" + buildCache, "GOMODCACHE=" + modules, "GOPROXY=off", "GOTOOLCHAIN=local",
	}, ran.Env, "expected go to use the caches and to download nothing")
}

func TestReport_says_in_gomagis_words_why_it_failed(t *testing.T) {
	t.Setenv("GOMODCACHE", t.TempDir())
	run := func(_ context.Context, cmd sandbox.Command) ([]byte, error) {
		_, err := io.WriteString(cmd.Stderr, "--- FAIL: TestGrade\nexit status 1\n")
		if err != nil {
			t.Errorf("write stderr: %v", err)
		}

		return nil, &sandbox.CommandError{Err: errors.New("exit status 1")}
	}

	_, _, err := gomagi.Report(t.Context(), run, "/pinned/gomagi", t.TempDir())

	var failed *gomagi.RunError
	require.ErrorAs(t, err, &failed)
	require.ErrorContains(t, failed, "gomagi could not run:\n--- FAIL: TestGrade\nexit status 1",
		"expected gomagi's words as it wrote them")
}

func TestReport_names_once_each_package_whose_tests_gomagi_left_out(t *testing.T) {
	t.Setenv("GOMODCACHE", t.TempDir())
	run := func(_ context.Context, cmd sandbox.Command) ([]byte, error) {
		_, err := io.WriteString(cmd.Stderr, "ran 3 mutants\n"+
			"m/a: the survivors did not run with the tests of m/other: exit status 1\n"+
			"m/b: the survivors did not run with the tests of m/other: exit status 1\n"+
			"the survivors did not run with the tests of other packages: go list failed\n")
		if err != nil {
			t.Errorf("write stderr: %v", err)
		}

		return []byte("the report"), nil
	}

	_, notRun, err := gomagi.Report(t.Context(), run, "/pinned/gomagi", t.TempDir())

	require.NoError(t, err)
	require.Equal(t, []string{"m/other", "other packages"}, notRun, "expected each name once")
}

func TestReport_fails_when_the_run_does(t *testing.T) {
	errRun := errors.New("boom")
	run := func(context.Context, sandbox.Command) ([]byte, error) { return nil, errRun }

	report, _, err := gomagi.Report(t.Context(), run, "/pinned/gomagi", t.TempDir())

	require.ErrorIs(t, err, errRun)
	require.Nil(t, report, "expected no report from a failed run")
}
