// Passes testifylint checker bool-compare.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBoolCompare(t *testing.T) {
	got := len("ab") == 2

	require.True(t, got, "expected length check to hold")
}
