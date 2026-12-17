package store_test

import (
	"errors"
	"testing"

	"example.com/fixture/store"
)

func TestGet(t *testing.T) {
	if !errors.Is(store.Get(1), store.ErrConflict) {
		t.Fatal("want conflict")
	}
}
