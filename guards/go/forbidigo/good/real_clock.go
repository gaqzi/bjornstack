// Passes a-no-real-clock: code takes a clock (forbidigo).
// Catalog row a-no-real-clock (guards/go/catalog.md), source go.md clock-inject.

// Package good is the compliant form of each bad/ file.
package good

import "time"

// nower tells the current instant.
type nower interface {
	Now() time.Time
}

// IsExpired reports whether deadline has passed.
func IsExpired(c nower, deadline time.Time) bool {
	return c.Now().After(deadline)
}

// Age is how long ago start was.
func Age(c nower, start time.Time) time.Duration {
	return c.Now().Sub(start)
}

// Remaining is how long until deadline.
func Remaining(c nower, deadline time.Time) time.Duration {
	return deadline.Sub(c.Now())
}
