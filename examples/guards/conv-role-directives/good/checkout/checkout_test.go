package checkout_test

import (
	"context"
	"testing"

	"example.com/guards/conv-role-directives/good/checkout"
	"example.com/guards/conv-role-directives/good/order"
)

func TestCheckout_Total(t *testing.T) {
	o := order.Order{ID: "o1", Lines: []order.Line{{SKU: "apple", Qty: 2}}}
	prices := func(_ context.Context, got order.Order) (map[string]int, error) {
		return map[string]int{"apple": 120}, nil
	}
	total := func(order.Order, map[string]int) int { return 240 }
	c := checkout.New(prices, total)

	got, err := c.Total(t.Context(), o)

	if err != nil || got != 240 {
		t.Fatalf("expected 240, got %d, %v", got, err)
	}
}
