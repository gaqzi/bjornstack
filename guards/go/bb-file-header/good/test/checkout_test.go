// The checkout rules (sums, discounts, rounding) are unit tested in
// package cart. This file keeps only the path through the real entry
// point, which no unit test can see.

package test_test

import (
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCheckout_Total(t *testing.T) {
	t.Parallel()

	out, err := exec.CommandContext(t.Context(), "go", "run", "github.com/gaqzi/bjornstack/guards/go/bb-file-header/good/cmd/checkout", "500", "250").CombinedOutput()

	require.NoError(t, err, "expected checkout to run, output:\n%s", out)
	require.Equal(t, "750\n", string(out), "expected the total in cents")
}
