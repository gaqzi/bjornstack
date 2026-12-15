// Package good follows languages/go.md enum-start (catalog row
// b-enum-start, docs/guards/go-catalog.md): Status starts at one, so an
// Order whose status was never set fails Validate.
package good

import "errors"

// Status is where an order is in its life.
type Status int

// The statuses an order moves through. Zero is no status.
const (
	Pending Status = iota + 1
	Paid
	Shipped
)

// Order is one customer order.
type Order struct {
	ID     string
	Status Status
}

var errUnknownStatus = errors.New("unknown order status")

// Validate reports an order whose status is not one of the enum's.
func (o Order) Validate() error {
	if o.Status < Pending || o.Status > Shipped {
		return errUnknownStatus
	}
	return nil
}
