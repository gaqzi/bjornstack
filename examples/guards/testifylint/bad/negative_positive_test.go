// Breaks testifylint checker negative-positive.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNegativePositive(t *testing.T) {
	got := len("abc")

	require.Greater(t, got, 0, "expected some bytes")
}
