// Package ordertest holds the compliance suites for package order's
// interfaces.
package ordertest

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/good/order"
)

// RepositoryTest runs the Repository scenarios against a fresh
// instance from factory in each one.
func RepositoryTest(t *testing.T, factory func(t *testing.T) order.Repository) {
	t.Helper()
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

// NotifierTest runs the Notifier scenarios against a fresh instance
// from factory in each one.
func NotifierTest(t *testing.T, factory func(t *testing.T) order.Notifier) {
	t.Helper()
	t.Run("Notify", func(t *testing.T) {
		t.Run("an order is accepted", func(t *testing.T) {
			err := factory(t).Notify(order.Order{ID: "o1"})

			require.NoError(t, err)
		})
	})
}
