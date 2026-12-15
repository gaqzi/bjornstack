// Breaks a-no-real-clock: code under test reads the real clock (forbidigo).
// Catalog row a-no-real-clock (docs/guards/go-catalog.md), source go.md clock-inject.

// Package bad breaks each rule of the forbidigo block once.
package bad

import (
	"time"
	wall "time"
)

// IsExpired reports whether deadline has passed.
func IsExpired(deadline time.Time) bool {
	return time.Now().After(deadline)
}

// Age is how long ago start was.
func Age(start time.Time) time.Duration {
	return time.Since(start)
}

// Remaining is how long until deadline.
func Remaining(deadline time.Time) time.Duration {
	return time.Until(deadline)
}

// Stamp reads the clock through an aliased import; analyze-types sees it.
func Stamp() int64 {
	return wall.Now().Unix()
}
