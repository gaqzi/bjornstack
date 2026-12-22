package shop_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"shop"
	"shop/internal/testsetup/a"
)

func TestOrder_Literals(t *testing.T) {
	_ = shop.Order{ID: "x"}        // want `struct literal of shop.Order, which testsetup/a builds: use a.Order\(\)`
	_ = &shop.Order{}              // want `struct literal of shop.Order`
	_ = []shop.Line{{SKU: "pear"}} // want `struct literal of shop.Line`
	_ = shop.Receipt{Total: 1}
	_ = shop.Buyer{Name: "x"}
	_ = a.Order().WithTotal(5).Build()
}

func TestOrder_FieldCompare(t *testing.T) {
	want := a.Order().Build()
	got := a.Order().Build()

	require.Equal(t, want.Total, got.Total) // want `Equal compares one field, Total`
	assert.Equal(t, want.Buyer, got.Buyer)  // want `Equal compares one field, Buyer`
	require.Equal(t, want.Hook, got.Hook)
	require.Equal(t, want.Weight, got.Weight)
	require.Equal(t, want.Total, got.Lines)
	require.Equal(t, want, got)
	require.InDelta(t, want.Weight, got.Weight, 0.01)
}
