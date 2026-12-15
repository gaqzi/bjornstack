// Passes testifylint checker float-compare.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFloatCompare(t *testing.T) {
	got := 0.1 + 0.2

	require.InDelta(t, 0.3, got, 1e-9, "expected the sum")
}
