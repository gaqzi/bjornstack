// Rule: testpackage. Catalog a-test-pkg (go.md test-pkg:184).

package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/testpackage/good"
)

func TestSum(t *testing.T) {
	t.Parallel()
	require.Equal(t, 3, good.Sum(1, 2), "expected 1 + 2")
}
