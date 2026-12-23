// Package check_test runs check.sh on bad/ and good/: the script is
// glue around deadcode, comm and awk, so the black-box run is its
// test. A project with a file name that no committed file may have is
// built when the test runs.
package check_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type run struct {
	exitCode int
	lines    []string
}

func checkScript(t *testing.T, pattern string) run {
	t.Helper()
	return runScript(t, ".", "./check.sh", pattern)
}

// runScript runs script on pattern with dir as the working directory.
func runScript(t *testing.T, dir, script, pattern string) run {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), script, pattern)
	cmd.Dir = dir
	out, err := cmd.Output()
	got := run{lines: strings.Split(strings.TrimSpace(string(out)), "\n")}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		got.exitCode = exit.ExitCode()
	} else {
		require.NoError(t, err)
	}
	return got
}

func TestCheck_Bad(t *testing.T) {
	got := checkScript(t, "./bad/...")

	require.Equal(t, run{exitCode: 1, lines: []string{
		"bad/cart/cart.go:29:16: Cart.Lines is exported, but only tests reach it; reshape the boundary or move it into an internal/ package (pkg-internal)",
		"bad/cart/cart.go:35:6: Discount is exported, but only tests reach it; reshape the boundary or move it into an internal/ package (pkg-internal)",
	}}, got, "expected the two exports only tests reach")
}

func TestCheck_Good(t *testing.T) {
	got := checkScript(t, "./good/...")

	require.Equal(t, run{exitCode: 0, lines: []string{""}}, got, "expected no report, not of internal/testsetup or internal/testsetup/a either")
}

func TestCheck_OldLayout(t *testing.T) {
	got := checkScript(t, "./testdata/legacy/...")

	require.Equal(t, run{exitCode: 1, lines: []string{
		"testdata/legacy/test/a/a.go:8:6: OnlyTests is exported, but only tests reach it; reshape the boundary or move it into an internal/ package (pkg-internal)",
	}}, got, "expected test/a of the old layout to be reported like any package")
}

// writeModule writes files, keyed by their slash path, under a new
// temporary directory and returns that directory.
func writeModule(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, body := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755), "expected to make the directory of %s", name)
		require.NoError(t, os.WriteFile(path, []byte(body), 0o644), "expected to write %s", name)
	}
	return root
}

// A file name with ':' breaks the module zip, so none is committed.
func TestCheck_a_file_named_with_a_colon_and_a_tab_reports_in_line_order(t *testing.T) {
	script, err := filepath.Abs("check.sh")
	require.NoError(t, err, "expected the absolute path of check.sh")
	dir := writeModule(t, map[string]string{
		"go.mod":          "module example.com/shop\n\ngo 1.27\n",
		"main.go":         "package main\n\nfunc main() {}\n",
		"lib/lib: \tx.go": "package lib\n\nfunc Zeta() {}\nfunc Alpha() {}\n",
		"lib/x_test.go":   "package lib_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/shop/lib\"\n)\n\nfunc TestLib(t *testing.T) {\n\tlib.Zeta()\n\tlib.Alpha()\n}\n",
	})

	got := runScript(t, dir, script, "./...")

	require.Equal(t, run{exitCode: 1, lines: []string{
		"lib/lib: \tx.go:3:6: Zeta is exported, but only tests reach it; reshape the boundary or move it into an internal/ package (pkg-internal)",
		"lib/lib: \tx.go:4:6: Alpha is exported, but only tests reach it; reshape the boundary or move it into an internal/ package (pkg-internal)",
	}}, got, "expected both exports only a test reaches, in line order")
}
