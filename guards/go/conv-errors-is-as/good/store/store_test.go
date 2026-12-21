package store_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-errors-is-as/good/store"
)

func TestStore_Reserve(t *testing.T) {
	err := store.Reserve(0, 1)

	require.ErrorContains(t, err, "item 0 is out of stock", "expected the facts of the failure")
}
