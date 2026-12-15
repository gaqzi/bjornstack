// The checkout rules (sums, discounts, rounding) are unit tested in
// package cart. This file keeps only the path through the real entry
// point, which no unit test can see.

package test

import (
	"testing"

	"example.com/guards/bb-file-header/good/cart"
)

func TestCheckout_Total(t *testing.T) {
	got := cart.Total(500, 250)

	if got != 750 {
		t.Errorf("expected total 750, got %d", got)
	}
}
