// Breaks a-no-equalerror: a test compares an error's whole text (forbidigo).
// Catalog row a-no-equalerror (guards/go/catalog.md), source go.md err-test-identity.

package bad_test

import (
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/forbidigo/bad"
	"github.com/stretchr/testify/require"
)

func TestFind(t *testing.T) {
	err := bad.Find("ada")

	require.EqualError(t, err, "load user ada: not found", "expected not found")
}
