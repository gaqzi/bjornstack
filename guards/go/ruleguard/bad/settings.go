// Package bad holds code the errwrap analyzer flags, one case per rule.
// Each violation names its rule and its catalog source.
package bad

import (
	"errors"
	"fmt"
	"os"
)

var ErrBadHeader = errors.New("bad header")

// LoadBoth wraps two causes.
// b-errorf-one-w, guards/go/catalog.md; languages/go.md err-wrap-verb.
func LoadBoth(path string) error {
	_, errOpen := os.Open(path)
	_, errStat := os.Stat(path)
	return fmt.Errorf("load settings %w and %w", errOpen, errStat)
}

// LoadMiddle puts %w before the text that follows it.
// b-errorf-w-position, guards/go/catalog.md; languages/go.md err-wrap-where.
func LoadMiddle(path string) error {
	_, err := os.Open(path)
	return fmt.Errorf("load settings: %w, for %s", err, path)
}

// LoadFailedTo says "failed to" instead of naming the action.
// b-errmsg-no-failed-to, guards/go/catalog.md; languages/go.md err-wrap-where.
func LoadFailedTo(path string) error {
	_, err := os.Open(path)
	return fmt.Errorf("failed to load settings for %s: %w", path, err)
}

// ErrUnable says "unable to" in a sentinel.
// b-errmsg-no-failed-to, guards/go/catalog.md; languages/go.md err-wrap-where.
var ErrUnable = errors.New("unable to reach the store")

// ParseHeader returns a header error.
func ParseHeader(raw string) error {
	if raw == "" {
		return fmt.Errorf("%w: empty", ErrBadHeader)
	}
	return nil
}
