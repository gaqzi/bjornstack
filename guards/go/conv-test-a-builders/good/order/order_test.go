package order_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-a-builders/good/internal/testsetup/a"
	"github.com/gaqzi/bjornstack/guards/go/conv-test-a-builders/good/order"
)

func TestSummarise_Cents(t *testing.T) {
	o := a.Order().WithLines(a.Line().WithQty(2).Build()).Build()

	got := order.Summarise(o)

	require.Equal(t, a.Summary().WithCents(240).Build(), got, "expected the total in cents")
}

func TestSummarise_Gift(t *testing.T) {
	o := a.Order().WithNote("gift").Build()

	got := order.Summarise(o)

	require.Equal(t, a.Summary().Gift().Build(), got, "expected a gift")
}

func TestSummarise_NoGift(t *testing.T) {
	o := a.Order().WithNote("rush").Build()

	got := order.Summarise(o)

	require.Equal(t, a.Summary().Build(), got, "expected no gift")
}

func TestSummarise_Discount(t *testing.T) {
	o := a.Order().Modify(func(o *order.Order) { o.Discount = 0.1 }).Build()

	require.InDelta(t, 0.1, o.Discount, 0.001, "expected the discount kept")
}
