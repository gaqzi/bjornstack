// Breaks testifylint checker float-compare.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFloatCompare(t *testing.T) {
	got := 0.1 + 0.2

	require.Equal(t, 0.3, got, "expected the sum")
}
