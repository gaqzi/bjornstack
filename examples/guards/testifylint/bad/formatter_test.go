// Breaks testifylint checker formatter.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFormatter(t *testing.T) {
	in := "x"

	_, err := strconv.Atoi(in)

	require.Error(t, err, fmt.Sprintf("expected %q to be rejected", in))
}
