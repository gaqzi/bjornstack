package a_test

import (
	"testing"

	"example.com/fixture/store"
	"example.com/fixture/store/storetest"
	"example.com/fixture/test/a"
)

func TestStore(t *testing.T) {
	storetest.StoreTest(t, func(t *testing.T) store.Store { return a.Store{} })
}
