// Package bad keeps orders and leaves its failures undocumented.
package bad

import (
	"errors"
	"fmt"
)

// ErrNotFound means no order has the id.
var ErrNotFound = errors.New("order not found")

// LimitError means the quantity is over the limit.
type LimitError struct{ Limit int }

func (e *LimitError) Error() string { return fmt.Sprintf("over the limit of %d", e.Limit) }

// Get returns the order with the id.
//
// Flagged: doc-comments ("including the error identities a caller may
// branch on"), catalog row c-doc-content (convention
// v-identity-documented). A caller cannot tell from the doc that it
// may branch on the sentinel.
func Get(id int) (string, error) {
	if id != 1 {
		return "", fmt.Errorf("get order %d: %w", id, ErrNotFound)
	}
	return "order 1", nil
}

// Reserve reserves qty of the item.
func Reserve(item, qty int) error {
	// Flagged: doc-comments, catalog row c-doc-content. The doc does not
	// say the failure comes as a pointer to the limit type, the target a
	// caller passes to errors.As. (This note sits in the body: in the doc
	// comment, naming the type would document it.)
	if qty > 10 {
		return &LimitError{Limit: 10}
	}
	return nil
}
