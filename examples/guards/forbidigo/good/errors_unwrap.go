// Passes a-no-errors-unwrap: compare with errors.Is (forbidigo).
// Catalog row a-no-errors-unwrap (docs/guards/go-catalog.md), source go.md err-compare.

package good

import (
	"errors"
	"fmt"
)

// ErrNotFound is returned when no user has the id.
var ErrNotFound = errors.New("not found")

// Find looks up a user; every id is unknown, so it always fails with
// ErrNotFound.
func Find(id string) error {
	return fmt.Errorf("load user %s: %w", id, ErrNotFound)
}

// IsNotFound matches ErrNotFound anywhere in the chain.
func IsNotFound(err error) bool {
	return errors.Is(err, ErrNotFound)
}
