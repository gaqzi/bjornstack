// Package good follows v-pointer-identity: every error type declares
// Error on a pointer receiver, so the errors.As target is always *T.
package good

import "errors"

// ConflictError reports a write that lost a race. It comes as
// *ConflictError.
type ConflictError struct{ Key string }

func (e *ConflictError) Error() string { return "conflict on " + e.Key }

// NotFoundError reports a missing key. It comes as *NotFoundError.
type NotFoundError struct{ Key string }

func (e *NotFoundError) Error() string { return "not found: " + e.Key }

// Get returns *NotFoundError for any key.
func Get(key string) error { return &NotFoundError{Key: key} }

// Put returns *ConflictError for any key.
func Put(key string) error { return &ConflictError{Key: key} }

// IsNotFound reports whether err holds a *NotFoundError.
func IsNotFound(err error) bool {
	var nf *NotFoundError
	return errors.As(err, &nf)
}
