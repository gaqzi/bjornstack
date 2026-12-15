// Passes a-no-equalerror: the test checks the identity (forbidigo).
// Catalog row a-no-equalerror (docs/guards/go-catalog.md), source go.md err-test-identity.

package good_test

import (
	"testing"

	"example.com/guards/forbidigo/good"
	"github.com/stretchr/testify/require"
)

func TestFind(t *testing.T) {
	err := good.Find("ada")

	require.ErrorIs(t, err, good.ErrNotFound, "expected not found")
}
