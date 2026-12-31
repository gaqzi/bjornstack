package gomagi_test

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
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

	report, notRun, err := gomagi.Report(t.Context(), run, "/pinned/gomagi",
		gomagi.Target{Root: module, Dir: module, Since: "0123abc"})

	require.NoError(t, err)
	require.Empty(t, notRun, "expected no tests to have been left out")
	require.Equal(t, "the report", string(report), "expected the report of the run")
	require.Equal(t, []string{
		"/pinned/gomagi", "run", "--diff", "0123abc", "--include-mutators", "all",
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

// A go of its own stands in, and prints as its module cache the GOTOOLCHAIN it
// was run with: with local, go downloads no newer one that go.mod asks for.
func TestReport_asks_a_go_that_downloads_no_other_for_the_module_cache(t *testing.T) {
	tools := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(tools, "go"), []byte("#!/bin/sh\necho \"$GOTOOLCHAIN\"\n"), 0o700),
		"setup: write the go that stands in")
	t.Setenv("PATH", tools)
	t.Setenv("GOTOOLCHAIN", "auto")
	module := t.TempDir()
	var ran sandbox.Command
	run := func(_ context.Context, cmd sandbox.Command) ([]byte, error) {
		ran = cmd

		return nil, nil
	}

	_, _, err := gomagi.Report(t.Context(), run, "/pinned/gomagi", gomagi.Target{Root: module, Dir: module})

	require.NoError(t, err)
	require.Equal(t, []string{"local"}, ran.Read, "expected go to have been told to stay as it is")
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

	_, _, err := gomagi.Report(t.Context(), run, "/pinned/gomagi", wholeOf(t.TempDir()))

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

	_, notRun, err := gomagi.Report(t.Context(), run, "/pinned/gomagi", wholeOf(t.TempDir()))

	require.NoError(t, err)
	require.Equal(t, []string{"m/other", "other packages"}, notRun, "expected each name once")
}

func TestReport_fails_when_the_run_does(t *testing.T) {
	errRun := errors.New("boom")
	run := func(context.Context, sandbox.Command) ([]byte, error) { return nil, errRun }

	report, _, err := gomagi.Report(t.Context(), run, "/pinned/gomagi", wholeOf(t.TempDir()))

	require.ErrorIs(t, err, errRun)
	require.Nil(t, report, "expected no report from a failed run")
}

// wholeOf is the whole of the module in root, checked from there.
func wholeOf(root string) gomagi.Target {
	return gomagi.Target{Root: root, Dir: root, Since: "HEAD"}
}

// linkedModule makes a module with a folder calc/sum, and returns its root and
// a symbolic link to calc.
func linkedModule(t *testing.T) (root, link string) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err, "setup: resolve the module's folder")
	require.NoError(t, os.MkdirAll(filepath.Join(root, "calc", "sum"), 0o750), "setup: make calc/sum")
	link = filepath.Join(t.TempDir(), "link")
	require.NoError(t, os.Symlink(filepath.Join(root, "calc"), link), "setup: link calc")

	return root, link
}

func TestReport_has_gomagi_check_the_packages_the_patterns_name_in_the_folder(t *testing.T) {
	t.Setenv("GOMODCACHE", t.TempDir())
	root, link := linkedModule(t)
	calc := filepath.Join(root, "calc")
	cases := []struct {
		name     string
		dir      string
		packages []string
		want     []string
	}{
		{name: "the whole module with none, from any folder", dir: calc, packages: nil, want: []string{"./..."}},
		{name: "a package below the root", dir: root, packages: []string{"./calc"}, want: []string{"./calc"}},
		{name: "the folder itself", dir: calc, packages: []string{"."}, want: []string{"./calc"}},
		{name: "all below the folder", dir: calc, packages: []string{"./..."}, want: []string{"./calc/..."}},
		{name: "the root, from below", dir: calc, packages: []string{".."}, want: []string{"."}},
		{
			name: "several, one beside the folder", dir: calc,
			packages: []string{"./sum/", "../other"}, want: []string{"./calc/sum", "./other"},
		},
		{name: "a folder reached by a symbolic link", dir: link, packages: []string{"./sum"}, want: []string{"./calc/sum"}},
		{name: "outside the module, as it is from the root", dir: root, packages: []string{"../x"}, want: []string{"../x"}},
		{
			name: "an import path, as it is", dir: calc,
			packages: []string{"example.com/m/calc", ".hidden"}, want: []string{"example.com/m/calc", ".hidden"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var ran sandbox.Command
			run := func(_ context.Context, cmd sandbox.Command) ([]byte, error) {
				ran = cmd

				return nil, nil
			}

			_, _, err := gomagi.Report(t.Context(), run, "/pinned/gomagi",
				gomagi.Target{Root: root, Dir: c.dir, Packages: c.packages})

			require.NoError(t, err)
			args := ran.Args("report.json")
			require.Equal(t, c.want, args[slices.Index(args, "report.json")+1:], "expected gomagi to check these")
		})
	}
}
