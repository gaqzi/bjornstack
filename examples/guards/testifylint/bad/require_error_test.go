// Breaks testifylint checker require-error.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequireError(t *testing.T) {
	got, err := strconv.Atoi("12")

	assert.NoError(t, err, "expected a number")
	require.Equal(t, 12, got, "expected twelve")
}
