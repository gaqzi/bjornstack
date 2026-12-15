// Package order places orders.
package order

import "errors"

// ErrNotFound means no order has the id.
var ErrNotFound = errors.New("order not found")

// Order is one customer order.
type Order struct {
	ID    string
	Total int
}

// Repository stores orders. memory and file implement it.
type Repository interface {
	// Save stores o, replacing an order with the same ID.
	Save(o Order) error
	// Get returns the order with the id, or ErrNotFound.
	Get(id string) (Order, error)
}

// Notifier tells the customer about an order. memory and file
// implement it.
//
// Flagged: compliance-suite ("When an interface has two
// implementations ... write one exported <Interface>Test"), catalog row
// c-compliance-suite. There is no ordertest.NotifierTest.
type Notifier interface {
	// Notify sends a message about o.
	Notify(o Order) error
}
