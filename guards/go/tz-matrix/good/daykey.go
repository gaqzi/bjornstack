// Package good turns a stored Unix timestamp into a UTC day key. Its
// tests pass under every machine zone check.sh sets.
package good

import "time"

// DayKey returns the day a Unix timestamp falls on, as YYYY-MM-DD.
// The time is converted to UTC before formatting, so the machine's zone
// does not leak into the key.
func DayKey(unix int64) string {
	return time.Unix(unix, 0).UTC().Format(time.DateOnly)
}
