// Package bad breaks v-pointer-identity (docs/guards/go-catalog.md,
// "Conventions that unlock guards"; row c-err-pitfalls-facts,
// err-as-pointer).
package bad

import "errors"

// ConflictError reports a write that lost a race. Breaks
// v-pointer-identity: Error is on a value receiver, so the type is
// returned as a value and a caller's errors.As target is
// ConflictError, not *ConflictError. Flagged by pointer-identity.
type ConflictError struct{ Key string }

func (e ConflictError) Error() string { return "conflict on " + e.Key }

// NotFoundError reports a missing key. It follows the convention.
type NotFoundError struct{ Key string }

func (e *NotFoundError) Error() string { return "not found: " + e.Key }

// Get returns *NotFoundError for any key.
func Get(key string) error { return &NotFoundError{Key: key} }

// IsNotFound breaks err-as-pointer: the target is a NotFoundError
// value, which does not implement error, so errors.As panics. Flagged
// by go vet's errorsas.
func IsNotFound(err error) bool {
	var nf NotFoundError
	return errors.As(err, &nf)
}
