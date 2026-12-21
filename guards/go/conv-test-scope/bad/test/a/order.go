// Package a holds the test data builders.
package a

import "github.com/gaqzi/bjornstack/guards/go/conv-test-scope/bad/orders"

// OrderBuilder builds an orders.Order.
type OrderBuilder struct{ o orders.Order }

// Order starts from a valid order with a static id.
func Order() *OrderBuilder {
	return &OrderBuilder{o: orders.Order{
		Tenant: "tenant-0b5c",
		ID:     "4d1e1f7a-0000-4000-8000-000000000001",
		Cents:  10000,
	}}
}

// WithID sets the id.
func (b *OrderBuilder) WithID(id string) *OrderBuilder { b.o.ID = id; return b }

// WithTenant sets the tenant.
func (b *OrderBuilder) WithTenant(t string) *OrderBuilder { b.o.Tenant = t; return b }

// Build returns the order.
func (b *OrderBuilder) Build() orders.Order { return b.o }
