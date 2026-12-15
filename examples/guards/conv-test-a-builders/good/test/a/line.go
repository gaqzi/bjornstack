package a

import "example.com/guards/conv-test-a-builders/good/order"

type LineBuilder struct{ l order.Line }

func Line() *LineBuilder { return &LineBuilder{l: order.Line{SKU: "apple", Qty: 1, Cents: 120}} }

func (b *LineBuilder) WithQty(qty int) *LineBuilder { b.l.Qty = qty; return b }

func (b *LineBuilder) NoQty() *LineBuilder { b.l.Qty = 0; return b }

func (b *LineBuilder) EdgeCases() map[string]*LineBuilder {
	return map[string]*LineBuilder{"NoQty": Line().NoQty()}
}

func (b *LineBuilder) Build() order.Line { return b.l }
