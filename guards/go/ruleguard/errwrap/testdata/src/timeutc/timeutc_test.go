package timeutc

import "time"

func mustLoad() *time.Location { return nil }

func times(loc *time.Location) {
	stockholm := loc

	_ = time.Date(2024, 1, 2, 3, 4, 5, 6, time.UTC)
	_ = time.Date(2024, 1, 2, 3, 4, 5, 6, stockholm)  // want `b-test-time-utc: build test times with time.Date\(\.\.\., time.UTC\), not stockholm \(go.md test-time\)`
	_ = time.Date(2024, 1, 2, 3, 4, 5, 6, mustLoad()) // want `b-test-time-utc: build test times with time.Date\(\.\.\., time.UTC\), not mustLoad\(\) \(go.md test-time\)`
	_ = time.Date(2024, 1, 2, 3, 4, 5, 6, time.Local) // want `b-test-time-utc: tests never use time.Local \(go.md test-time\)`
	_ = time.Now().In(time.Local)                     // want `b-test-time-utc: tests never use time.Local \(go.md test-time\)`
	_ = time.Now().In(time.UTC)
}
