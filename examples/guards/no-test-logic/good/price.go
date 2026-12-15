// Package good holds tests that keep languages/go.md no-test-logic
// (catalog row b-no-test-logic, docs/guards/go-catalog.md): the only
// loop is the table loop that calls t.Run, and every branch lives in
// an assertion function stored in the case.
package good

import (
	"errors"
	"fmt"
)

// ErrNegative is returned for a price below zero.
var ErrNegative = errors.New("negative price")

// Format renders a price in cents as "12.34". A negative price fails
// with ErrNegative.
func Format(cents int) (string, error) {
	if cents < 0 {
		return "", fmt.Errorf("format %d: %w", cents, ErrNegative)
	}
	return fmt.Sprintf("%d.%02d", cents/100, cents%100), nil
}
