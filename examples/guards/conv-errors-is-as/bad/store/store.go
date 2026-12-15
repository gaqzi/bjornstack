// Package store keeps orders.
package store

import (
	"errors"
	"fmt"
)

// ErrNotFound is returned by Get when no order has the id. The app
// answers it with 404, so it earns its identity.
var ErrNotFound = errors.New("order not found")

// ErrOutOfStock is returned by Reserve when the item has no stock.
//
// Flagged: err-identity, catalog row c-err-identity (convention
// v-errors-is-as). Only the test below tells it apart; no caller
// handles it differently, so it should be an inline error.
var ErrOutOfStock = errors.New("out of stock")

// LimitError is returned by Reserve when the quantity is over the
// limit.
//
// Flagged: err-identity, catalog row c-err-identity. No errors.As or
// errors.AsType names it.
type LimitError struct{ Limit int }

func (e *LimitError) Error() string { return fmt.Sprintf("over the limit of %d", e.Limit) }

// Get returns ErrNotFound for any id but 1.
func Get(id int) (string, error) {
	if id != 1 {
		return "", ErrNotFound
	}
	return "order 1", nil
}

// Reserve returns ErrOutOfStock for item 0 and a *LimitError for a
// quantity over 10.
func Reserve(item, qty int) error {
	if item == 0 {
		return ErrOutOfStock
	}
	if qty > 10 {
		return &LimitError{Limit: 10}
	}
	return nil
}
