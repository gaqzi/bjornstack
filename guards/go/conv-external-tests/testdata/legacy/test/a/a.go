// Package a is production code: test/a is the old layout.
package a

// Used is reached from main.
func Used() {}

// OnlyTests is reached only by a test.
func OnlyTests() {}
