// Package order declares this module's error identities.
package order

import "errors"

// ErrNotFound is a sentinel.
var ErrNotFound = errors.New("order not found")

// Code is an error by value.
type Code int

func (Code) Error() string { return "code" }

// ConflictError is an error by pointer.
type ConflictError struct{}

func (*ConflictError) Error() string { return "conflict" }
