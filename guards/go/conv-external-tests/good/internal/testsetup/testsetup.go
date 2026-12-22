// Package testsetup holds the helpers the tests share. Only tests
// reach its exports, which is what it is for.
package testsetup

// Quantity is the number of items the tests add to a line.
func Quantity() int { return 2 }
