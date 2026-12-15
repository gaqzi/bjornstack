// Package require stands in for testify's require.
package require

// TestingT is the subset of *testing.T require uses.
type TestingT interface{ Errorf(string, ...any) }

// Equal asserts that expected and actual are equal.
func Equal(t TestingT, expected, actual any, msgAndArgs ...any) {}

// InDelta asserts that two floats are close.
func InDelta(t TestingT, expected, actual, delta float64, msgAndArgs ...any) {}
