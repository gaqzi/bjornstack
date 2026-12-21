// Package a holds the shared test data builders.
package a

import "github.com/gaqzi/bjornstack/guards/go/conv-test-a-builders/bad/order"

type OrderBuilder struct{ o order.Order }

func Order() *OrderBuilder {
	return &OrderBuilder{o: order.Order{ID: "order-1", Lines: []order.Line{Line().Build()}}}
}

func (b *OrderBuilder) Modify(fns ...func(*order.Order)) *OrderBuilder {
	for _, fn := range fns {
		fn(&b.o)
	}
	return b
}

func (b *OrderBuilder) NoLines() *OrderBuilder { b.o.Lines = nil; return b }

func (b *OrderBuilder) EdgeCases() map[string]*OrderBuilder {
	return map[string]*OrderBuilder{"NoLines": Order().NoLines()}
}

func (b *OrderBuilder) Build() order.Order { return b.o }
