// Passes testifylint checker len.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLen(t *testing.T) {
	got := []string{"a", "b"}

	require.Len(t, got, 2, "expected two items")
}
