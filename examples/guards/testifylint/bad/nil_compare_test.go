// Breaks testifylint checker nil-compare.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNilCompare(t *testing.T) {
	var got *int

	require.Equal(t, nil, got, "expected no value")
}
