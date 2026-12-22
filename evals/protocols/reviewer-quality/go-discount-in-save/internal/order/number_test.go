package order_test

import (
	"testing"

	"example.com/shop/internal/order"
)

func TestNumber_PadsTheSequenceToFourDigits(t *testing.T) {
	if got := order.Number(42); got != "ORD-0042" {
		t.Errorf("Number(42) = %q, want ORD-0042", got)
	}
}
