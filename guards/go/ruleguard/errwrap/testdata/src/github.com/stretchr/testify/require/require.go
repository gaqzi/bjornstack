// Package require stubs the testify functions the analyzer matches.
package require

type TestingT interface{ Errorf(string, ...any) }

func Equal(t TestingT, expected, actual any, msgAndArgs ...any)       {}
func EqualValues(t TestingT, expected, actual any, msgAndArgs ...any) {}
func NoError(t TestingT, err error, msgAndArgs ...any)                {}
