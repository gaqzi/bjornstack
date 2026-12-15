// Breaks testifylint checker blank-import.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"testing"

	_ "github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBlankImport(t *testing.T) {
	require.Equal(t, 1, 1+0, "expected sum to be one")
}
