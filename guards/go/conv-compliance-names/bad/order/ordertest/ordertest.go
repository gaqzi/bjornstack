// Package ordertest holds the compliance suites for package order's
// interfaces.
package ordertest

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/bad/order"
)

// RepositoryTest runs the Repository scenarios against a fresh
// instance from factory in each one.
func RepositoryTest(t *testing.T, factory func(t *testing.T) order.Repository) {
	t.Run("Get", func(t *testing.T) {
		t.Run("a saved order comes back", func(t *testing.T) {
			r := factory(t)
			require.NoError(t, r.Save(order.Order{ID: "o1", Total: 250}))

			got, err := r.Get("o1")

			require.NoError(t, err)
			require.Equal(t, order.Order{ID: "o1", Total: 250}, got, "expected the saved order")
		})
		t.Run("an unknown id is ErrNotFound", func(t *testing.T) {
			_, err := factory(t).Get("nope")

			require.ErrorIs(t, err, order.ErrNotFound)
		})
	})
}
