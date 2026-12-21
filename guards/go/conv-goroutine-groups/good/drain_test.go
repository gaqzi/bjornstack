package good_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-goroutine-groups/good"
)

func TestDrainer_Close(t *testing.T) {
	d := good.NewDrainer(t.Context())

	d.Close()
}

var errFetch = errors.New("fetch failed")

func TestFetchAll(t *testing.T) {
	fetches := []func(context.Context) error{
		func(context.Context) error { return errFetch },
		func(ctx context.Context) error { <-ctx.Done(); return nil },
	}

	err := good.FetchAll(t.Context(), fetches)

	require.ErrorIs(t, err, errFetch, "expected the first fetch's error, with the second cancelled")
}
