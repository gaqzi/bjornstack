// Passes testifylint checker blank-import.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBlankImport(t *testing.T) {
	require.Equal(t, 1, 1+0, "expected sum to be one")
}
