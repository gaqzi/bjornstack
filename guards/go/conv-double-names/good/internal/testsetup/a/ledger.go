// Package a holds the builders and the shared stateful doubles.
package a

// FakeLedger records postings in memory; it passes
// ledgertest.LedgerTest. Capitalised because it lives under testsetup/a.
type FakeLedger struct {
	Posted []int64
}

// Post records cents.
func (f *FakeLedger) Post(cents int64) error {
	f.Posted = append(f.Posted, cents)
	return nil
}
