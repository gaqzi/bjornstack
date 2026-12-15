// Package assert is a stub of testify's assert for the analyzer tests.
package assert

type TestingT interface{ Errorf(string, ...any) }

func EqualValues(t TestingT, expected, actual any, msgAndArgs ...any) bool { return true }
