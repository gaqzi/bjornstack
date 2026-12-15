package checkout_test

import (
	"net/http"
	"testing"

	"example.com/guards/conv-role-directives/bad/checkout"
	"example.com/guards/conv-role-directives/bad/order"
	"example.com/guards/conv-role-directives/bad/prices"
)

func TestCheckout_Total(t *testing.T) {
	// Rule: languages/go.md coord-doubles; catalog row c-coord-doubles.
	// The coordinator gets the production client, not a double.
	c := checkout.New(prices.New(http.DefaultClient, "http://localhost:1"))

	_, err := c.Total(t.Context(), order.Order{ID: "o1"})

	if err == nil {
		t.Fatal("expected an error for an empty order")
	}
}
