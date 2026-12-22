// Package a holds builders; a builder panics for a state not written yet.
package a

type OrderBuilder struct{ state string }

func (b OrderBuilder) Refunded() OrderBuilder {
	panic("a.Order().Refunded: not written yet")
}

func (b OrderBuilder) Build() string {
	defer func() {
		_ = recover() // want `recover outside a //bs:recover function`
	}()
	return b.state
}
