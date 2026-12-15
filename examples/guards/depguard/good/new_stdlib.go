// Passes a-new-stdlib: new code on encoding/json/v2 and the stdlib uuid (depguard rule new-stdlib).
// Catalog row a-new-stdlib (docs/guards/go-catalog.md), source go.md new-stdlib, old-forms.

package good

import (
	"encoding/json/v2"
	"uuid"
)

// NewOrder starts an order with a fresh id.
func NewOrder() Order {
	return Order{ID: uuid.New().String()}
}

// Encode writes an order as JSON.
func Encode(o Order) ([]byte, error) {
	return json.Marshal(o)
}
