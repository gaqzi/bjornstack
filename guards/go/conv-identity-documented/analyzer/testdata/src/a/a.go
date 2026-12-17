package a

import (
	"errors"
	"fmt"
	"io"
)

var ErrNotFound = errors.New("not found")

var errClosed = errors.New("closed")

var ErrorCount = 3

type LimitError struct{ Limit int }

func (e *LimitError) Error() string { return fmt.Sprint(e.Limit) }

type QuotaError struct{}

func (QuotaError) Error() string { return "quota" }

// Get returns the item, or ErrNotFound when there is none.
func Get(id int) (string, error) {
	if id == 0 {
		return "", ErrNotFound
	}
	return "item", nil
}

// Find returns the item.
func Find(id int) (string, error) { // want `Find returns ErrNotFound, but its doc comment does not name it \(doc-comments\)`
	if id == 0 {
		return "", fmt.Errorf("find %d: %w", id, ErrNotFound)
	}
	return "item", nil
}

// Reserve reserves qty items.
func Reserve(qty int) error { // want `Reserve returns LimitError, but its doc comment does not name it` `Reserve returns QuotaError, but its doc comment does not name it`
	if qty > 10 {
		return &LimitError{Limit: 10}
	}
	if qty > 5 {
		return QuotaError{}
	}
	return nil
}

// Book fails with a *LimitError over ten.
func Book(qty int) error {
	if qty > 10 {
		return &LimitError{Limit: 10}
	}
	return nil
}

// Close closes.
func Close() error { return errClosed }

// Read reads.
func Read(r io.Reader) error {
	_, err := r.Read(nil)
	if err == io.EOF {
		return io.EOF
	}
	return fmt.Errorf("read: %v", ErrNotFound)
}

// Store keeps items.
type Store struct{}

// Load loads an item.
func (Store) Load(id int) error { // want `Load returns ErrNotFound, but its doc comment does not name it`
	return ErrNotFound
}

func lookup(id int) error { return ErrNotFound }

// Later returns a function.
func Later() func() error {
	return func() error { return ErrNotFound }
}

// Partial fails with ErrNotFoundy, a longer word.
func Partial() error { // want `Partial returns ErrNotFound, but its doc comment does not name it`
	return ErrNotFound
}
