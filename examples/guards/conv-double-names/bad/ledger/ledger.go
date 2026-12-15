// Package ledger records postings.
package ledger

import "errors"

// Ledger posts an amount in cents.
type Ledger interface {
	Post(cents int64) error
}

// ErrClosed is returned by a closed ledger.
var ErrClosed = errors.New("ledger closed")

// FakeLedger records postings in memory. Breaks v-double-names
// (docs/guards/go-catalog.md, "Conventions that unlock guards"; row
// c-doubles-home): a production package exports a test double.
type FakeLedger struct {
	Posted []int64
}

// Post records cents.
func (f *FakeLedger) Post(cents int64) error {
	f.Posted = append(f.Posted, cents)
	return nil
}
