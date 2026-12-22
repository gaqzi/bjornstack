// Package a sits in the test/a of the old layout: it is production
// code to the guard.
package a

// Elder implements store.Older.
type Elder struct{}

// Age ages.
func (Elder) Age() {}
