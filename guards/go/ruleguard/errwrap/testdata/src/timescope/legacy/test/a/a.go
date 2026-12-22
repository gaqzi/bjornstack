// Package a sits where the old layout kept builders: no rule of the
// test files applies to it.
package a

import "time"

func Build(loc *time.Location) time.Time {
	return time.Date(2024, 1, 2, 3, 4, 5, 6, loc)
}
