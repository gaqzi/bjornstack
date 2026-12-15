// Package order holds orders and their totals.
//
//bs:domain
package order

import (
	"errors"
	"fmt"
)

// ErrEmpty means the order has no lines.
var ErrEmpty = errors.New("empty order")

// Order is a customer's order.
type Order struct {
	ID    string
	Lines []Line
}

// Line is one SKU and its quantity.
type Line struct {
	SKU string
	Qty int
}

// Validate returns ErrEmpty for an order with no lines.
func Validate(o Order) error {
	if len(o.Lines) == 0 {
		// Rule: languages/go.md err-wrap-verb; catalog row c-err-edge-verb.
		// Above the edge, %v drops the identity callers match on.
		return fmt.Errorf("order %s: %v", o.ID, ErrEmpty)
	}
	return nil
}
