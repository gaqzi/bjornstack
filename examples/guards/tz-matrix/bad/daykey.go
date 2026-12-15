// Package bad turns a stored Unix timestamp into a day key in the
// machine's zone. Its tests pass under TZ=UTC and fail east and west of
// UTC, which check.sh catches (b-tz-matrix, docs/guards/go-catalog.md;
// strategies/utc-computation.md run-tests-in-other-zones).
package bad

import "time"

// DayKey returns the day a Unix timestamp falls on, as YYYY-MM-DD.
// time.Unix returns the time in the machine's zone, and nothing converts
// it to UTC before formatting.
func DayKey(unix int64) string {
	return time.Unix(unix, 0).Format(time.DateOnly)
}
