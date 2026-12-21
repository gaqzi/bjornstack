package store_test

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/ctx-keys/good/store"
)

// TestMain may start from context.Background() (ctx-sources).
func TestMain(m *testing.M) {
	if _, err := store.LoadContext(context.Background(), "warm-up"); err != nil {
		os.Exit(1)
	}
	os.Exit(m.Run())
}

func TestLoadContext_ReturnsID(t *testing.T) {
	got, err := store.LoadContext(t.Context(), "a1")

	require.NoError(t, err)
	require.Equal(t, "a1", got)
}
