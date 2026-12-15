// Rule: revive dot-imports. Catalog a-dot-import.

package good_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUpper(t *testing.T) {
	t.Parallel()
	require.Equal(t, "A", strings.ToUpper("a"), "expected the letter upper-cased")
}
