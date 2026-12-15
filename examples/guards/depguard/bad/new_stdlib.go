// Breaks a-new-stdlib: new code on encoding/json v1, google/uuid, gofrs/uuid (depguard rule new-stdlib).
// Catalog row a-new-stdlib (docs/guards/go-catalog.md), source go.md new-stdlib, old-forms.

package bad

import (
	"encoding/json"

	gofrs "github.com/gofrs/uuid/v5"
	"github.com/google/uuid"
)

// NewOrder starts an order with a fresh id.
func NewOrder() Order {
	return Order{ID: uuid.NewString()}
}

// NewOrderID is the same through gofrs/uuid.
func NewOrderID() string {
	return gofrs.Must(gofrs.NewV7()).String()
}

// Encode writes an order as JSON.
func Encode(o Order) ([]byte, error) {
	return json.Marshal(o)
}
