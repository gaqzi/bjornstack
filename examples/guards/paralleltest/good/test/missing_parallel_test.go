// Passes a-paralleltest-bb: the black-box test calls t.Parallel (paralleltest).
// Catalog row a-paralleltest-bb (docs/guards/go-catalog.md), source go.md test-isolation.

package test_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGreet(t *testing.T) {
	t.Parallel()

	got := greet(t, "ada")

	require.Equal(t, "hello, ada\n", got, "expected a greeting")
}
