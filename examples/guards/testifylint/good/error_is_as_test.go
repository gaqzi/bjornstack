// Passes testifylint checker error-is-as.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

var errNotFound = errors.New("not found")

func TestErrorIsAs(t *testing.T) {
	err := fmt.Errorf("load user: %w", errNotFound)

	require.ErrorIs(t, err, errNotFound, "expected not found")
}
