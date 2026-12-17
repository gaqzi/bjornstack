// Package ledger records postings.
package ledger

import "errors"

// Ledger posts an amount in cents.
type Ledger interface {
	Post(cents int64) error
}

// ErrClosed is returned by a closed ledger.
var ErrClosed = errors.New("ledger closed")
