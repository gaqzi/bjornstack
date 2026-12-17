package mem_test

import (
	"testing"

	"example.com/fixture/mem"
	"example.com/fixture/store"
	"example.com/fixture/store/storetest"
)

func TestStore(t *testing.T) {
	storetest.StoreTest(t, func(t *testing.T) store.Store { return mem.Store{} })
}
