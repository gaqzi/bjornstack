// Package bad breaks v-scrub-shape (docs/guards/go-catalog.md,
// "Conventions that unlock guards"; rows c-scrub-validate and
// c-scrub-collect).
package bad

import (
	"errors"
	"fmt"
)

// Order is the domain value.
type Order struct {
	ID  string
	Qty int32
}

// ErrNoID is a sentinel for a missing id.
var ErrNoID = errors.New("missing id")

// orderIn is the wire input. Breaks c-scrub-validate: Qty has no
// validate tag and Validate never reads it, and Note is neither tagged
// nor marked validate:"-".
type orderIn struct {
	ID   string `json:"id" validate:"required"`
	Qty  int    `json:"qty"`
	Note string `json:"note"`
}

// Validate checks the fields the tags do not.
func (in orderIn) Validate() []string { return nil }

// scrubOrder breaks c-scrub-collect: it returns a sentinel wrapped with
// %w and a Join, so a caller branching on the result sees one cause
// stand for all. It also narrows Qty with no range check (gosec G115).
func scrubOrder(in orderIn) (Order, error) {
	if in.ID == "" {
		return Order{}, fmt.Errorf("order: %w", ErrNoID)
	}
	if v := in.Validate(); v != nil {
		errs := make([]error, 0, len(v))
		for _, m := range v {
			errs = append(errs, errors.New(m))
		}
		return Order{}, errors.Join(errs...)
	}
	return Order{ID: in.ID, Qty: int32(in.Qty)}, nil
}
