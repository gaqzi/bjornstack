// Passes a-no-gocmp-prod: production code compares with the stdlib (depguard rule no-gocmp-in-production).
// Catalog row a-no-gocmp-prod (docs/guards/go-catalog.md), source go.md test-protobuf, err-equate-errors.

// Package good is the compliant form of each bad/ file.
package good

import "slices"

// Order is one customer order.
type Order struct {
	ID    string   `json:"id"`
	Items []string `json:"items"`
}

// Changed reports whether an order differs from its last saved form.
func Changed(saved, current Order) bool {
	return saved.ID != current.ID || !slices.Equal(saved.Items, current.Items)
}
