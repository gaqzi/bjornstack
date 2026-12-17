// Package good follows v-scrub-shape: every wire input field is
// tagged, read in Validate, or marked validate:"-", and scrubOrder
// returns the package's rejection type.
package good

import (
	"math"
	"strconv"
)

// Order is the domain value.
type Order struct {
	ID  string
	Qty int32
}

// Violation is one failed constraint: field, value and constraint.
type Violation struct {
	Field, Value, Constraint string
}

// RejectionError lists every violation in one record. It comes as
// *RejectionError.
type RejectionError struct {
	Violations []Violation
}

func (r *RejectionError) Error() string {
	return "order rejected: " + strconv.Itoa(len(r.Violations)) + " violations"
}

// orderIn is the wire input. ID is checked by its tag, Qty in
// Validate, and Note is not acted on.
type orderIn struct {
	ID   string `json:"id" validate:"required"`
	Qty  int    `json:"qty"`
	Note string `json:"note" validate:"-"`
}

// Validate checks Qty: positive and within int32.
func (in orderIn) Validate() []Violation {
	if in.Qty <= 0 || in.Qty > math.MaxInt32 {
		return []Violation{{Field: "qty", Value: strconv.Itoa(in.Qty), Constraint: "1..MaxInt32"}}
	}
	return nil
}

// scrubOrder turns the wire input into an Order, or returns a
// *RejectionError holding every violation.
func scrubOrder(in orderIn) (Order, error) {
	var violations []Violation
	if in.ID == "" {
		violations = append(violations, Violation{Field: "id", Value: "", Constraint: "required"})
	}
	violations = append(violations, in.Validate()...)
	if len(violations) > 0 {
		return Order{}, &RejectionError{Violations: violations}
	}
	// Validate checked this range already; G115 sees only a check in
	// the same function, so the conversion repeats it.
	if in.Qty <= 0 || in.Qty > math.MaxInt32 {
		return Order{}, &RejectionError{Violations: []Violation{{Field: "qty", Value: strconv.Itoa(in.Qty), Constraint: "1..MaxInt32"}}}
	}
	return Order{ID: in.ID, Qty: int32(in.Qty)}, nil
}
