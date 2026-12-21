package checkout_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/checkout"
	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/order"
)

func TestCheckout_Total(t *testing.T) {
	o := order.Order{ID: "o1", Lines: []order.Line{{SKU: "apple", Qty: 2}}}
	prices := func(context.Context, order.Order) (map[string]int, error) {
		return map[string]int{"apple": 120}, nil
	}
	total := func(order.Order, map[string]int) int { return 240 }
	c := checkout.New(prices, total)

	got, err := c.Total(t.Context(), o)

	require.NoError(t, err, "expected the checkout to price the order")
	require.Equal(t, 240, got, "expected the total")
}
