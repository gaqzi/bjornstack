// Package a holds the shared builders.
package a

import "shop"

type OrderBuilder struct{ o shop.Order }

func Order() *OrderBuilder {
	return &OrderBuilder{o: shop.Order{ID: "order-1", Total: 100, Lines: []shop.Line{Line().Build()}}}
}

func (b *OrderBuilder) WithTotal(total int) *OrderBuilder { b.o.Total = total; return b }

func (b *OrderBuilder) Modify(fns ...func(*shop.Order)) *OrderBuilder {
	for _, fn := range fns {
		fn(&b.o)
	}
	return b
}

func (b *OrderBuilder) NoLines() *OrderBuilder { b.o.Lines = nil; return b }

func (b *OrderBuilder) EdgeCases() map[string]*OrderBuilder {
	return map[string]*OrderBuilder{"NoLines": Order().NoLines()}
}

func (b *OrderBuilder) Build() shop.Order { return b.o }
