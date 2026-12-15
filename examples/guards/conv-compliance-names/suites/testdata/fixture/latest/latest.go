// Package latest ends in "test" but is no suite package.
package latest

// Version implements store.Clock, so Clock has two implementations
// once this package counts; it has no suite.
type Version struct{}

// Now returns 1.
func (Version) Now() int { return 1 }
