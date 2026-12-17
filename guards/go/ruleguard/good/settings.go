// Package good passes every ruleguard rule in rules/rules.go.
package good

import (
	"errors"
	"fmt"
	"os"
)

// ErrBadHeader is returned when a settings header is empty.
var ErrBadHeader = errors.New("bad header")

// Load wraps one cause, at the end, naming the action.
func Load(path string) error {
	_, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("load settings for %s: %w", path, err)
	}
	return nil
}

// ParseHeader puts the category sentinel first, which err-wrap-where
// allows. An empty header fails with ErrBadHeader.
func ParseHeader(raw string) error {
	if raw == "" {
		return fmt.Errorf("%w: empty", ErrBadHeader)
	}
	return nil
}

// Describe formats a second error with %v, not %w.
func Describe(first, second error) error {
	return fmt.Errorf("close store: %v: %w", second, first)
}
