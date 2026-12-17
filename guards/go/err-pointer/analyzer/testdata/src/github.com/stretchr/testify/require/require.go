// Package require is a stub of testify's require for the analyzer
// tests.
package require

type TestingT interface {
	Errorf(format string, args ...any)
	FailNow()
}

func ErrorIs(t TestingT, err, target error, _ ...any)     {}
func ErrorAs(t TestingT, err error, target any, _ ...any) {}
