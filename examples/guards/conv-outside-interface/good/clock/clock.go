// Package clock is the one package that reads the real clock
// (languages/go.md clock-inject).
package clock

import "time"

// System reads the machine's clock.
type System struct{}

// Now returns the current time.
func (System) Now() time.Time { return time.Now() }
