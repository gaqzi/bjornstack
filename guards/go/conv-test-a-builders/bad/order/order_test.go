package order_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-a-builders/bad/internal/testsetup/a"
	"github.com/gaqzi/bjornstack/guards/go/conv-test-a-builders/bad/order"
)

func TestSummarise_Cents(t *testing.T) {
	// Rule: languages/go.md test-whole-value; catalog row
	// c-test-whole-value. A struct literal of a type testsetup/a builds.
	o := order.Order{ID: "order-1", Lines: []order.Line{{SKU: "apple", Qty: 2, Cents: 120}}}

	got := order.Summarise(o)

	// Same rule: comparing one field instead of the whole value.
	require.Equal(t, order.Summary{Cents: 240}.Cents, got.Cents, "expected the total in cents")
}

func TestSummarise_Gift(t *testing.T) {
	// Rule: languages/go.md builders-modify; catalog row
	// c-builders-states. Note is set through Modify here and in the
	// next test, and OrderBuilder has no WithNote.
	o := a.Order().Modify(func(o *order.Order) { o.Note = "gift" }).Build()
	want := order.Summarise(a.Order().Modify(func(o *order.Order) { o.Note = "gift" }).Build())

	got := order.Summarise(o)

	require.Equal(t, want.Gift, got.Gift, "expected a gift")
}

func TestSummarise_NoGift(t *testing.T) {
	o := a.Order().Modify(func(o *order.Order) { o.Note = "rush" }).Build()

	got := order.Summarise(o)

	require.Equal(t, order.Summary{ID: "order-1", Cents: 120}, got, "expected no gift")
}
