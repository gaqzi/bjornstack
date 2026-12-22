// One case, kept small on purpose: the example has no unit tests, and
// this black-box case is the path through the price binary, which
// script/cover builds with coverage on and counts into cover.out.

package test_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPrice_Gross(t *testing.T) {
	t.Parallel()
	price := exec.CommandContext(t.Context(), priceBinary(t), "10000", "2500")
	price.Env = append(os.Environ(), "GOCOVERDIR="+os.Getenv("PRICE_COVERDIR"))

	out, err := price.CombinedOutput()

	require.NoError(t, err, "expected price to run, output:\n%s", out)
	require.Equal(t, "12500\n", string(out), "expected 25% VAT on 100.00 to make 125.00")
}

// priceBinary returns the binary script/cover built, named by PRICE_BIN,
// and builds one when the test runs without the script. Such a run needs
// -count=1: Go's test cache does not see the sources of a binary built in
// a subprocess, so it would replay a stale pass after they change.
func priceBinary(t *testing.T) string {
	t.Helper()
	if built := os.Getenv("PRICE_BIN"); built != "" {
		return built
	}
	built := filepath.Join(t.TempDir(), "price")
	out, err := exec.CommandContext(t.Context(), "go", "build", "-o", built, "../../cmd/price").CombinedOutput()
	require.NoError(t, err, "expected price to build, output:\n%s", out)
	return built
}
