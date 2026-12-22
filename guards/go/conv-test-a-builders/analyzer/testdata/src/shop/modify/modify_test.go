package modify_test

import (
	"testing"

	"shop"
	"shop/internal/testsetup/a"
)

func TestOrder_ModifyNote(t *testing.T) {
	_ = a.Order().Modify(func(o *shop.Order) {
		o.Note = "gift" // want `field Note is set through OrderBuilder.Modify in 2 tests: add WithNote to the builder`
		o.Total = 3
		o.Buyer.Name = "ann" // want `field Buyer is set through OrderBuilder.Modify in 2 tests: add WithBuyer`
	}).Build()
}

func TestOrder_ModifyNoteAgain(t *testing.T) {
	_ = a.Order().Modify(func(o *shop.Order) { o.Note = "rush" }).Build() // want `field Note is set through OrderBuilder.Modify in 2 tests`
	_ = a.Order().Modify(func(o *shop.Order) { o.Total = 9 }).Build()
	_ = a.Order().Modify(func(o *shop.Order) { o.ID = "once" }).Build()
}

func TestOrder_ModifyBuyer(t *testing.T) {
	_ = a.Order().Modify(func(x *shop.Order) { x.Buyer = shop.Buyer{} }).Build() // want `field Buyer is set through OrderBuilder.Modify in 2 tests`
}
