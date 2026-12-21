// Package checkout prices an order.
package checkout

import (
	"context"

	"github.com/gaqzi/bjornstack/guards/go/conv-flag-registry/good/flags"
)

// Total returns the order total in öre: with VAT when VATIncluded is
// on, and without shipping over 50000 öre when FreeShipping is on.
func Total(ctx context.Context, cents, shipping int64) int64 {
	if flags.On(ctx, flags.VATIncluded) {
		cents = cents * 125 / 100
	}
	if flags.On(ctx, flags.FreeShipping) && cents > 50000 {
		shipping = 0
	}
	return cents + shipping
}
