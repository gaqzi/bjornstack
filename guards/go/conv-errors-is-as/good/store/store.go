// Package store keeps orders.
package store

import (
	"errors"
	"fmt"
)

// ErrNotFound is returned by Get when no order has the id.
var ErrNotFound = errors.New("order not found")

// LimitError is returned by Reserve when the quantity is over the
// limit; the app tells the caller the limit.
type LimitError struct{ Limit int }

func (e *LimitError) Error() string { return fmt.Sprintf("over the limit of %d", e.Limit) }

// Get returns ErrNotFound for any id but 1.
func Get(id int) (string, error) {
	if id != 1 {
		return "", ErrNotFound
	}
	return "order 1", nil
}

// Reserve fails for item 0 with an inline error, since no caller
// handles it differently, and with a *LimitError for a quantity over
// 10.
func Reserve(item, qty int) error {
	if item == 0 {
		return fmt.Errorf("item %d is out of stock", item)
	}
	if qty > 10 {
		return &LimitError{Limit: 10}
	}
	return nil
}
