// Package assert stubs the testify functions the analyzer matches.
package assert

type TestingT interface{ Errorf(string, ...any) }

func Equal(t TestingT, expected, actual any, msgAndArgs ...any) bool { return true }
