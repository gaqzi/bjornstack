// Package expvar stands in for the standard library's expvar, a
// metrics package coordinators may read.
package expvar

// Int is a counter.
type Int struct{ n int64 }

// Add adds delta.
func (i *Int) Add(delta int64) { i.n += delta }

// NewInt returns a counter.
func NewInt(string) *Int { return &Int{} }
