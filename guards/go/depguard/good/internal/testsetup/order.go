// Package testsetup builds the inputs black-box tests send to the
// system.
package testsetup

// OrderBuilder builds the arguments of an order command.
type OrderBuilder struct{ items []string }

// Order is an order of one tea.
func Order() *OrderBuilder { return &OrderBuilder{items: []string{"tea"}} }

// WithItems sets the items of the order.
func (b *OrderBuilder) WithItems(items ...string) *OrderBuilder {
	b.items = items
	return b
}

// Args returns the arguments of the order command.
func (b *OrderBuilder) Args() []string { return b.items }
