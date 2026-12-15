// Package assert is a stub of testify's assert for the analyzer tests.
package assert

type TestingT interface {
	Errorf(format string, args ...any)
}

type CollectT struct{}

func (*CollectT) Errorf(format string, args ...any) {}
func (*CollectT) FailNow()                          {}

type Assertions struct{ t TestingT }

func New(t TestingT) *Assertions                                { return &Assertions{t} }
func (a *Assertions) Equal(expected, actual any, _ ...any) bool { return true }
func Equal(t TestingT, expected, actual any, _ ...any) bool     { return true }
func NoError(t TestingT, err error, _ ...any) bool              { return true }
