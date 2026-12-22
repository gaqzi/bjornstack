// Package a builds the tests' data. Only tests reach its exports,
// which is what it is for.
package a

// Price is the price in cents the tests give a line.
func Price() int { return 100 }
