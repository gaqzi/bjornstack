// Passes a-paralleltest-bb: the test runs in parallel as well as its subtests (tparallel).
// Catalog row a-paralleltest-bb (docs/guards/go-catalog.md), source go.md test-isolation.

package test_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGreet_Empty(t *testing.T) {
	t.Parallel()

	t.Run("no names get no greeting", func(t *testing.T) {
		t.Parallel()

		got := greet(t)

		require.Empty(t, got, "expected no greeting")
	})
}
