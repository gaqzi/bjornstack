// Breaks testifylint checker compares.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCompares(t *testing.T) {
	got := len("abc")

	require.True(t, got == 3, "expected three bytes")
}
