// Package good keeps orders and documents its failures.
package good

import (
	"errors"
	"fmt"
)

// ErrNotFound means no order has the id.
var ErrNotFound = errors.New("order not found")

// LimitError means the quantity is over the limit.
type LimitError struct{ Limit int }

func (e *LimitError) Error() string { return fmt.Sprintf("over the limit of %d", e.Limit) }

// Get returns the order with the id, or an error wrapping ErrNotFound
// when no order has it.
func Get(id int) (string, error) {
	if id != 1 {
		return "", fmt.Errorf("get order %d: %w", id, ErrNotFound)
	}
	return "order 1", nil
}

// Reserve reserves qty of the item. Over the limit it fails with a
// *LimitError holding the limit.
func Reserve(item, qty int) error {
	if qty > 10 {
		return &LimitError{Limit: 10}
	}
	return nil
}
