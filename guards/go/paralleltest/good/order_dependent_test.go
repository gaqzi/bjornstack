// Passes a-shuffle: each unit test builds its own state, so any order passes.
// Catalog row a-shuffle (guards/go/catalog.md), source go.md test-isolation; strategies/isolated-test-execution.md validate-parallel-safety.

package good_test

import (
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/paralleltest/good"
	"github.com/stretchr/testify/require"
)

// Unit tests outside internal/test/ do not call t.Parallel by default (go.md
// test-isolation); the exclusion rule keeps paralleltest off them.
func TestGreet(t *testing.T) {
	got := good.Greet("ada")

	require.Equal(t, "hello, ada", got, "expected a greeting")
}

func TestGreet_EmptyName(t *testing.T) {
	got := good.Greet("")

	require.Equal(t, "hello, ", got, "expected a bare greeting")
}
