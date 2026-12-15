// Passes a-paralleltest-bb: a black-box test that calls t.Setenv stays
// serial, as go.md test-isolation says; paralleltest exempts it.
// Catalog row a-paralleltest-bb (docs/guards/go-catalog.md).

package test_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGreet_WithEnv(t *testing.T) {
	t.Setenv("LANG", "C")

	got := greet(t, "ada")

	require.Equal(t, "hello, ada\n", got, "expected a greeting")
}
