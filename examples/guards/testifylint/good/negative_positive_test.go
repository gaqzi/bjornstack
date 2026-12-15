// Passes testifylint checker negative-positive.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNegativePositive(t *testing.T) {
	got := len("abc")

	require.Positive(t, got, "expected some bytes")
}
