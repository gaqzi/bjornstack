// Breaks testifylint checker equal-values.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEqualValues(t *testing.T) {
	got := len("abc")

	require.EqualValues(t, 3, got, "expected three bytes")
}
