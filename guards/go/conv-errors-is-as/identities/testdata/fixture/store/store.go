// Package store is the fixture's package that declares identities.
package store

import "errors"

// ErrNotFound is handled by app through errors.Is.
var ErrNotFound = errors.New("not found")

// ErrConflict is named only by a test.
var ErrConflict = errors.New("conflict")

// ErrClosed is compared with == by app, which errors.Is does not see.
var ErrClosed = errors.New("closed")

var errInternal = errors.New("internal")

// ErrorCount is not an error.
var ErrorCount = 3

// ValidationError is handled by app through errors.As.
type ValidationError struct{ Field string }

func (e *ValidationError) Error() string { return e.Field }

// QuotaError is handled by app through errors.AsType.
type QuotaError struct{}

func (QuotaError) Error() string { return "quota" }

// RateError is handled by nobody.
type RateError struct{}

func (*RateError) Error() string { return "rate" }

// Get fails with every identity above.
func Get(n int) error {
	switch n {
	case 0:
		return ErrNotFound
	case 1:
		return ErrConflict
	case 2:
		return ErrClosed
	case 3:
		return &ValidationError{Field: "name"}
	case 4:
		return QuotaError{}
	case 5:
		return &RateError{}
	}
	return errInternal
}
