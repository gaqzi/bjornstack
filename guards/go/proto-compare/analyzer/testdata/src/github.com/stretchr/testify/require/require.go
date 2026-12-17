// Package require is a stub of testify's require for the analyzer
// tests.
package require

type TestingT interface{ Errorf(string, ...any) }

func Equal(t TestingT, expected, actual any, msgAndArgs ...any)    {}
func NotEqual(t TestingT, expected, actual any, msgAndArgs ...any) {}
func Len(t TestingT, object any, length int, msgAndArgs ...any)    {}

type Assertions struct{}

func New(t TestingT) *Assertions                                    { return nil }
func (a *Assertions) Equal(expected, actual any, msgAndArgs ...any) {}
