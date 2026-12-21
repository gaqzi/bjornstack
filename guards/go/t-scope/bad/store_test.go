package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/t-scope/bad"
)

// The subtest asserts through is, built from the parent's t, so its
// failure would be reported against TestStore_Add while the subtest
// prints PASS. The cleanup removes the name with the test's ctx, which
// is cancelled by then, so Remove always fails and the error is lost.
func TestStore_Add(t *testing.T) {
	is := require.New(t)
	ctx := t.Context()
	store := bad.NewStore()
	t.Cleanup(func() {
		_ = store.Remove(ctx, "ada")
	})

	t.Run("a new name is stored", func(t *testing.T) {
		err := store.Add(t.Context(), "ada")

		is.NoError(err, "expected the name to be stored")
	})
}
