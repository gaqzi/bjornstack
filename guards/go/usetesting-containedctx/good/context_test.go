// Rule: usetesting context-background and context-todo. Catalog
// a-test-ctx (go.md test-ctx:614).

package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/usetesting-containedctx/good"
)

func TestFetch(t *testing.T) {
	t.Parallel()
	err := good.Fetch(t.Context())

	require.NoError(t, err, "expected the fetch to succeed")
}
