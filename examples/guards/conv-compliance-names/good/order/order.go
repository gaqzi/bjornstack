// Package order places orders.
package order

import "errors"

// ErrNotFound means no order has the id.
var ErrNotFound = errors.New("order not found")

// Order is one customer order.
type Order struct {
	ID    string `json:"id"`
	Total int    `json:"total"`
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
type Notifier interface {
	// Notify sends a message about o.
	Notify(o Order) error
}
