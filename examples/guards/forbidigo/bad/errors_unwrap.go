// Breaks a-no-errors-unwrap: inspecting a chain with errors.Unwrap (forbidigo).
// Catalog row a-no-errors-unwrap (docs/guards/go-catalog.md), source go.md err-compare.

package bad

import (
	"errors"
	"fmt"
)

// ErrNotFound is returned when no user has the id.
var ErrNotFound = errors.New("not found")

// Find looks up a user; every id is unknown.
func Find(id string) error {
	return fmt.Errorf("load user %s: %w", id, ErrNotFound)
}

// IsNotFound misses ErrNotFound once it is wrapped twice or joined.
func IsNotFound(err error) bool {
	return errors.Unwrap(err) == ErrNotFound
}
