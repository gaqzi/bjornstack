// Package a holds the shared test data builders.
package a

import "github.com/gaqzi/bjornstack/guards/go/conv-test-a-builders/good/order"

// OrderBuilder builds an order.Order.
type OrderBuilder struct{ o order.Order }

// Order starts from an order of one Line.
func Order() *OrderBuilder {
	return &OrderBuilder{o: order.Order{ID: "order-1", Lines: []order.Line{Line().Build()}}}
}

func (b *OrderBuilder) WithNote(note string) *OrderBuilder { b.o.Note = note; return b }

func (b *OrderBuilder) WithLines(lines ...order.Line) *OrderBuilder { b.o.Lines = lines; return b }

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
