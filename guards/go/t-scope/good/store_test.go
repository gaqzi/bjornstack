package good_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/t-scope/good"
)

// The subtest asserts with its own t, and the cleanup detaches its ctx
// from the test's with context.WithoutCancel, so Remove still runs.
func TestStore_Add(t *testing.T) {
	ctx := t.Context()
	store := good.NewStore()
	t.Cleanup(func() {
		require.NoError(t, store.Remove(context.WithoutCancel(ctx), "ada"), "expected cleanup to remove the name")
	})

	t.Run("a new name is stored", func(t *testing.T) {
		err := store.Add(t.Context(), "ada")

		require.NoError(t, err, "expected the name to be stored")
	})
}
