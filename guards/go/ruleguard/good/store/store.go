// Package store closes a settings store. It is the edge to the file
// system.
//
//bs:edge
package store

import (
	"errors"
	"fmt"
	"os"
)

// ErrNotClosed means the store did not close.
var ErrNotClosed = errors.New("store not closed")

// Describe formats the file system's error with %v and wraps this
// module's own ErrNotClosed with the one %w.
func Describe(cause error) error {
	return fmt.Errorf("close store: %v: %w", cause, ErrNotClosed)
}

// Close closes f, or returns ErrNotClosed.
func Close(f *os.File) error {
	if err := f.Close(); err != nil {
		return Describe(err)
	}
	return nil
}

// StillOpen reports whether err left the store open.
func StillOpen(err error) bool { return errors.Is(err, ErrNotClosed) }
