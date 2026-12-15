// Breaks testifylint checker contains.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestContains(t *testing.T) {
	got := "hello world"

	require.True(t, strings.Contains(got, "world"), "expected greeting to name the world")
}
