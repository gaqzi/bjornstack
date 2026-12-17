// Package assert is a stub of testify's assert package, with the
// functions the analyzer tests call.
package assert

import "testing"

func Equal(t testing.TB, expected, actual interface{}, msgAndArgs ...interface{}) {}
func NoError(t testing.TB, err error, msgAndArgs ...interface{})                  {}
