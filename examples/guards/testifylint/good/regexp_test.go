// Passes testifylint checker regexp.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRegexp(t *testing.T) {
	got := "order-42"

	require.Regexp(t, `^order-\d+$`, got, "expected an order id")
}
