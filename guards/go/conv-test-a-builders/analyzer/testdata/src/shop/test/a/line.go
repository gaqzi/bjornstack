package a

import "shop"

type LineBuilder struct{ l shop.Line } // want `builder LineBuilder has no EdgeCases\(\) method`

func Line() *LineBuilder { return &LineBuilder{l: shop.Line{SKU: "apple", Qty: 1}} }

func (b *LineBuilder) Build() shop.Line { return b.l }

type notABuilder struct{}

func (notABuilder) Build(n int) shop.Line { return shop.Line{} }
