// Passes testifylint checker error-nil.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestErrorNil(t *testing.T) {
	_, err := strconv.Atoi("12")

	require.NoError(t, err, "expected a number")
}
