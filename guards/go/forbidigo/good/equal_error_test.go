// Passes a-no-equalerror: the test checks the identity (forbidigo).
// Catalog row a-no-equalerror (guards/go/catalog.md), source go.md err-test-identity.

package good_test

import (
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/forbidigo/good"
	"github.com/stretchr/testify/require"
)

func TestFind(t *testing.T) {
	err := good.Find("ada")

	require.ErrorIs(t, err, good.ErrNotFound, "expected not found")
}
