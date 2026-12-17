// Package cmp is a stub of go-cmp for the analyzer tests.
package cmp

type Option interface{}

func Diff(x, y any, opts ...Option) string { return "" }
func Equal(x, y any, opts ...Option) bool  { return true }
