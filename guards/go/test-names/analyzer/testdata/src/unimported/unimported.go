// Package unimported is not imported by its external test.
package unimported

// Cart has a method the external test does not look up.
type Cart struct{}

// Total is that method.
func (Cart) Total() int { return 0 }
