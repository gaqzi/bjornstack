// Package bad holds tests that break languages/go.md no-test-logic
// (catalog row b-no-test-logic, docs/guards/go-catalog.md): their bodies
// branch and loop, so a case can take a path no other case takes.
package bad

import (
	"errors"
	"fmt"
)

// ErrNegative is returned for a price below zero.
var ErrNegative = errors.New("negative price")

// Format renders a price in cents as "12.34".
func Format(cents int) (string, error) {
	if cents < 0 {
		return "", fmt.Errorf("format %d: %w", cents, ErrNegative)
	}
	return fmt.Sprintf("%d.%02d", cents/100, cents%100), nil
}
