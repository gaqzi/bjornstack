package checkout_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-flag-registry/good/checkout"
	"github.com/gaqzi/bjornstack/guards/go/conv-flag-registry/good/flags"
	"github.com/gaqzi/bjornstack/guards/go/conv-flag-registry/good/flagtest"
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

func TestTotal_FreeShipping(t *testing.T) {
	flagtest.OffOn(t, flags.FreeShipping, flagtest.Case[int64]{
		Act: total(60000, 4900),
		Off: is(64900),
		On:  is(60000),
	})
}
