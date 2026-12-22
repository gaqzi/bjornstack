// Black-box tests for the order command: they run the real binary and
// import only the test tree's own helpers (internal/testsetup), never the
// production package. Passes a-bb-no-prod-import (depguard rule
// black-box-no-production-import), catalog row a-bb-no-prod-import,
// source go.md bb-package. Rules are unit-tested next to the code.

package test_test

import (
	"os/exec"
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/depguard/good/internal/testsetup"
	"github.com/stretchr/testify/require"
)

func TestOrder(t *testing.T) {
	t.Parallel()

	cmd := exec.CommandContext(t.Context(), "go", append([]string{"run", "../../cmd/order"}, testsetup.Order().WithItems("tea", "coffee").Args()...)...)
	out, err := cmd.Output()

	require.NoError(t, err, "expected the order command to succeed")
	require.Equal(t, "valid order with 2 items\n", string(out), "expected the order to be valid")
}
