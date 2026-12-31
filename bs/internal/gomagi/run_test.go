package gomagi_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/gomagi"
)

// fakeGomagi is a script standing in for gomagi: it sets $out to what
// --output names, and then does what body says.
func fakeGomagi(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "gomagi")
	script := `#!/bin/sh
prev=
for a; do [ "$prev" = --output ] && out=$a; prev=$a; done
` + body
	require.NoError(t, os.WriteFile(path, []byte(script), 0o700), "setup: write the fake gomagi")

	return path
}

func TestReport_runs_gomagi_over_the_module_and_returns_its_report(t *testing.T) {
	path := fakeGomagi(t, `pwd > "$out"; printf '%s\n' "$@" >> "$out"`)
	dir, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err, "setup: resolve the module's folder")

	report, err := gomagi.Report(t.Context(), path, dir)

	require.NoError(t, err)
	lines := strings.Split(string(report), "\n")
	require.Len(t, lines, 12, "expected the folder and ten arguments")
	output := lines[9]
	require.Equal(t, []string{
		dir, "run", "--diff", "HEAD", "--include-mutators", "all",
		"--exclude-mutators", "detach-contexts,nil-contexts,change-strings",
		"--output", output, "./...", "",
	}, lines, "expected gomagi to be run so")
	require.Equal(t, ".json", filepath.Ext(output), "expected a JSON report")
	require.NoDirExists(t, filepath.Dir(output), "expected the report's folder to be removed")
}

func TestReport_fails_when_gomagi_does_also_with_a_report_written(t *testing.T) {
	path := fakeGomagi(t, `echo '{"files": {}}' > "$out"; exit 1`)

	report, err := gomagi.Report(t.Context(), path, t.TempDir())

	require.ErrorContains(t, err, "exit status 1")
	require.Nil(t, report, "expected no report from a failed run")
}
