package good

import (
	"errors"
	"fmt"
)

// ErrNoItems is returned for an order with no items.
var ErrNoItems = errors.New("no items")

// Validate checks that an order can be placed. An order with no items
// fails with ErrNoItems.
func Validate(o Order) error {
	if len(o.Items) == 0 {
		return fmt.Errorf("validate order %q: %w", o.ID, ErrNoItems)
	}
	return nil
}
