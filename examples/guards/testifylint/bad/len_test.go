// Breaks testifylint checker len.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLen(t *testing.T) {
	got := []string{"a", "b"}

	require.Equal(t, 2, len(got), "expected two items")
}
