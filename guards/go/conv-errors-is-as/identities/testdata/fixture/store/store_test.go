package store_test

import (
	"errors"
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/conv-errors-is-as/identities/testdata/fixture/store"
)

func TestGet(t *testing.T) {
	if !errors.Is(store.Get(1), store.ErrConflict) {
		t.Fatal("want conflict")
	}
}
