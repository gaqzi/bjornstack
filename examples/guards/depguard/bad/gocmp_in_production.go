// Breaks a-no-gocmp-prod: production code imports go-cmp (depguard rule no-gocmp-in-production).
// Catalog row a-no-gocmp-prod (docs/guards/go-catalog.md), source go.md test-protobuf, err-equate-errors.

// Package bad breaks each depguard rule once.
package bad

import "github.com/google/go-cmp/cmp"

// Order is one customer order.
type Order struct {
	ID    string
	Items []string
}

// Changed reports whether an order differs from its last saved form.
func Changed(saved, current Order) bool {
	return !cmp.Equal(saved, current)
}
