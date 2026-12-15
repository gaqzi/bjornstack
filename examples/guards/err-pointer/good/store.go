// Package good keeps languages/go.md err-identity and
// err-is-fresh-pointer (catalog rows b-err-return-pointer and
// b-err-is-fresh-pointer, docs/guards/go-catalog.md): Get returns its
// error type as error, and callers match it with errors.As.
package good

import "errors"

// NotFoundError says which key was missing.
type NotFoundError struct{ Key string }

func (e *NotFoundError) Error() string { return "not found: " + e.Key }

// Store holds values by key.
type Store struct{ values map[string]string }

// NewStore builds a store over values.
func NewStore(values map[string]string) *Store {
	return &Store{values: values}
}

// Get returns the value for key, or a *NotFoundError as error.
func (s *Store) Get(key string) (string, error) {
	v, ok := s.values[key]
	if !ok {
		return "", &NotFoundError{Key: key}
	}
	return v, nil
}

// IsNotFound reports whether err is a NotFoundError.
func IsNotFound(err error) bool {
	var target *NotFoundError
	return errors.As(err, &target)
}
