// Package check_test runs check.sh on bad/ and good/: the script is
// glue around deadcode, comm and awk, so the black-box run is its
// test.
package check_test

import (
	"errors"
	"os/exec"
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
	out, err := exec.CommandContext(t.Context(), "./check.sh", pattern).Output()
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
