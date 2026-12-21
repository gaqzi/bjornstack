package a

import "time"

func Build(loc *time.Location) time.Time {
	_ = time.Now().In(time.Local)                 // want `b-test-time-utc: build test times in time.UTC or from the injected clock, not time.Local \(go.md test-time\)`
	return time.Date(2024, 1, 2, 3, 4, 5, 6, loc) // want `b-test-time-utc: build test times with time.Date\(\.\.\., time.UTC\), not loc \(go.md test-time\)`
}
