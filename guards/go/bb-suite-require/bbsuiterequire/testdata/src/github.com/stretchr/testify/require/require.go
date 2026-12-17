// Package require is a stub of testify's require package, with the
// functions the analyzer tests call.
package require

import "testing"

func Equal(t testing.TB, expected, actual interface{}, msgAndArgs ...interface{}) {}
func NoError(t testing.TB, err error, msgAndArgs ...interface{})                  {}
