// Package clock reads the machine's clock.
package clock

import "time"

// Clock is the machine's clock. Its zero value is ready to use.
type Clock struct{}

// Now returns the current instant in UTC.
func (Clock) Now() time.Time {
	return time.Now().UTC()
}
