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
		return fmt.Errorf("order %s: %w", o.ID, ErrEmpty)
	}
	return nil
}

// Total sums the priced lines, with a tenth off above 100.00.
func Total(o Order, price map[string]int) int {
	total := 0
	for _, l := range o.Lines {
		total += price[l.SKU] * l.Qty
	}
	if total > 10000 {
		total -= total / 10
	}
	return total
}
