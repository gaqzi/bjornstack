// Package clock is the one place that reads the real clock; the
// exclusion rule for paths under clock/ allows time.Now here only.
// Catalog row a-no-real-clock, source go.md clock-inject.
package clock

import "time"

// Clock tells the current instant.
type Clock interface {
	Now() time.Time
}

// System is the real clock.
type System struct{}

// Now returns the current instant in UTC.
func (System) Now() time.Time { return time.Now().UTC() }

// Fixed is a clock stopped at one instant, for tests.
type Fixed time.Time

// Now returns the fixed instant.
func (f Fixed) Now() time.Time { return time.Time(f) }
