// Package storetest holds store's compliance suite.
package storetest

import (
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/suites/testdata/fixture/store"
)

// StoreTest runs the Store scenarios against factory.
func StoreTest(t *testing.T, factory func(t *testing.T) store.Store) {
	t.Run("get", func(t *testing.T) { _, _ = factory(t).Get(1) })
}
