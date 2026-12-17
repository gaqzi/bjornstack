// Package storetest holds store's compliance suite.
package storetest

import (
	"testing"

	"example.com/fixture/store"
)

// StoreTest runs the Store scenarios against factory.
func StoreTest(t *testing.T, factory func(t *testing.T) store.Store) {
	t.Run("get", func(t *testing.T) { _, _ = factory(t).Get(1) })
}
