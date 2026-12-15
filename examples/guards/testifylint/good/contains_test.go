// Passes testifylint checker contains.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestContains(t *testing.T) {
	got := "hello world"

	require.Contains(t, got, "world", "expected greeting to name the world")
}
