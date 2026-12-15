// Package a builds the inputs black-box tests send to the system.
package a

// OrderBuilder builds the arguments of an order command.
type OrderBuilder struct{ items []string }

// Order is an order of one tea.
func Order() *OrderBuilder { return &OrderBuilder{items: []string{"tea"}} }

// WithItems replaces the items.
func (b *OrderBuilder) WithItems(items ...string) *OrderBuilder {
	b.items = items
	return b
}

// Args is the command line for the order.
func (b *OrderBuilder) Args() []string { return b.items }
