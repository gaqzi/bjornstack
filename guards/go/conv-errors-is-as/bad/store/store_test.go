package store_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"example.com/guards/conv-errors-is-as/bad/store"
)

func TestStore_Reserve(t *testing.T) {
	err := store.Reserve(0, 1)

	require.ErrorIs(t, err, store.ErrOutOfStock)
}
