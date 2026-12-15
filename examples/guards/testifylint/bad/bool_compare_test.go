// Breaks testifylint checker bool-compare.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBoolCompare(t *testing.T) {
	got := len("ab") == 2

	require.Equal(t, true, got, "expected length check to hold")
}
