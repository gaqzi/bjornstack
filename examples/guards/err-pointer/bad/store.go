// Package bad breaks languages/go.md err-identity and
// err-is-fresh-pointer (catalog rows b-err-return-pointer and
// b-err-is-fresh-pointer, docs/guards/go-catalog.md): Get returns its
// error type as a pointer, so a nil *NotFoundError reaches the caller as
// a non-nil error, and IsNotFound compares against a fresh pointer that
// no error ever equals.
package bad

import "errors"

// NotFoundError says which key was missing.
type NotFoundError struct{ Key string }

func (e *NotFoundError) Error() string { return "not found: " + e.Key }

// Store holds values by key.
type Store struct{ values map[string]string }

// Get returns the value for key.
func (s *Store) Get(key string) (string, *NotFoundError) {
	v, ok := s.values[key]
	if !ok {
		return "", &NotFoundError{Key: key}
	}
	return v, nil
}

// Value returns the value for key as an error-returning call, the way
// most callers want it.
func (s *Store) Value(key string) (string, error) {
	return s.Get(key)
}

// IsNotFound reports whether err is a NotFoundError.
func IsNotFound(err error) bool {
	return errors.Is(err, &NotFoundError{})
}

// NewStore builds a store over values.
func NewStore(values map[string]string) *Store {
	return &Store{values: values}
}
