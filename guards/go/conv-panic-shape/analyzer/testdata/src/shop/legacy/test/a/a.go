// Package a is not testsetup/a: its panics are production code's.
package a

type OrderBuilder struct{}

func (b OrderBuilder) Refunded() OrderBuilder {
	panic("a.Order().Refunded: not written yet") // want `panic message is not a constant`
}
