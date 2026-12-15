// Passes testifylint checker useless-assert.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUselessAssert(t *testing.T) {
	got := len("abc")

	require.Equal(t, 3, got, "expected the length")
}
