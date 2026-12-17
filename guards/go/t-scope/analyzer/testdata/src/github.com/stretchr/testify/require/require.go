// Package require is a stub of testify's require for the analyzer
// tests.
package require

type TestingT interface {
	Errorf(format string, args ...any)
	FailNow()
}

type Assertions struct{ t TestingT }

func New(t TestingT) *Assertions                           { return &Assertions{t} }
func (a *Assertions) Equal(expected, actual any, _ ...any) {}
func Equal(t TestingT, expected, actual any, _ ...any)     {}
func NoError(t TestingT, err error, _ ...any)              {}
