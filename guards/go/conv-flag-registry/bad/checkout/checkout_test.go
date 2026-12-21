package checkout_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-flag-registry/bad/checkout"
	"github.com/gaqzi/bjornstack/guards/go/conv-flag-registry/bad/flags"
	"github.com/gaqzi/bjornstack/guards/go/conv-flag-registry/bad/flagtest"
)

func total(cents, shipping int64) func(context.Context) int64 {
	return func(ctx context.Context) int64 { return checkout.Total(ctx, cents, shipping) }
}

func is(want int64) func(*testing.T, int64) {
	return func(t *testing.T, got int64) {
		t.Helper()
		require.Equal(t, want, got, "expected the total to match")
	}
}

func TestTotal_VATIncluded(t *testing.T) {
	flagtest.OffOn(t, flags.VATIncluded, flagtest.Case[int64]{
		Act: total(10000, 0),
		Off: is(10000),
		On:  is(12500),
	})
}

// FreeShipping is tested only with the flag on, by hand: c-flag-test
// wants it through flagtest.OffOn.
func TestTotal_FreeShipping(t *testing.T) {
	got := checkout.Total(flags.With(context.Background(), flags.FreeShipping), 60000, 4900)

	require.Equal(t, int64(60000), got, "expected shipping waived")
}
