// Passes testifylint checker formatter.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFormatter(t *testing.T) {
	in := "x"

	_, err := strconv.Atoi(in)

	require.Errorf(t, err, "expected %q to be rejected", in)
}
