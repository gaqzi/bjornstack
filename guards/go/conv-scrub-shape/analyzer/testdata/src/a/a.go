package a

import (
	"errors"
	"fmt"
)

type Order struct{ ID string }

type Violation struct{ Field string }

type Rejection struct{ Violations []Violation }

func (r *Rejection) Error() string { return "rejected" }

var ErrMissing = errors.New("missing")

type orderIn struct {
	ID    string `json:"id" validate:"required,uuid"`
	Qty   int    `json:"qty"`
	Note  string `json:"note" validate:"-"`
	Price int    `json:"price"` // want `field Price of wire input orderIn has no validate tag and orderIn.Validate never reads it`
	Notes string // want `field Notes of wire input orderIn has no validate tag`
}

func (in orderIn) Validate() []Violation {
	if in.Qty <= 0 {
		return []Violation{{Field: "qty"}}
	}
	return nil
}

func scrubOrder(in orderIn) (Order, error) {
	if v := in.Validate(); v != nil {
		return Order{}, &Rejection{Violations: v}
	}
	return Order{ID: in.ID}, nil
}

// A second scrub of the same input reports its fields once.
func scrubOrderPatch(in *orderIn) (Order, error) {
	return Order{ID: in.ID}, nil
}

type lineIn struct {
	SKU string // want `field SKU of wire input lineIn has no validate tag and lineIn.Validate never reads it`
}

func scrubLine(in lineIn) error {
	return errors.Join(errors.New("a"), errors.New("b")) // want `scrubLine returns errors.Join`
}

type userIn struct {
	Name string `validate:"required"`
}

func scrubUser(in userIn) error {
	return fmt.Errorf("user %q: %w", in.Name, ErrMissing) // want `scrubUser returns a sentinel wrapped with %w`
}

func scrubUserLocal(in userIn) error {
	err := errors.New("local")
	return fmt.Errorf("user: %w", err)
}

func scrubUserNoWrap(in userIn) error {
	return fmt.Errorf("user %v", ErrMissing)
}

func scrubUserLiteral(in userIn) error {
	f := func() error { return errors.Join(ErrMissing) }
	return f()
}

// Not scrub functions: the names do not match, so neither check runs.
type looseIn struct{ Free string }

func scrubbed(in looseIn) error { return errors.Join(ErrMissing) }

func parseLoose(in looseIn) error { return errors.Join(ErrMissing) }

func collect() error { return errors.Join(ErrMissing) }
