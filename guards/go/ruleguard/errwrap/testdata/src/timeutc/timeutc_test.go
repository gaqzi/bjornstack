package timeutc

import (
	"testing"
	"time"
)

func mustLoad() *time.Location { return nil }

func times(loc *time.Location) {
	stockholm := loc

	_ = time.Date(2024, 1, 2, 3, 4, 5, 6, time.UTC)
	_ = time.Date(2024, 1, 2, 3, 4, 5, 6, stockholm)  // want `b-test-time-utc: build test times with time.Date\(\.\.\., time.UTC\), not stockholm \(go.md test-time\)`
	_ = time.Date(2024, 1, 2, 3, 4, 5, 6, mustLoad()) // want `b-test-time-utc: build test times with time.Date\(\.\.\., time.UTC\), not mustLoad\(\) \(go.md test-time\)`
	_ = time.Date(2024, 1, 2, 3, 4, 5, 6, time.Local) // want `b-test-time-utc: build test times in time.UTC or from the injected clock, not time.Local \(go.md test-time\)`
	_ = time.Now().In(time.Local)                     // want `b-test-time-utc: build test times in time.UTC or from the injected clock, not time.Local \(go.md test-time\)`
	_ = time.Now().In(time.UTC)
}

func pinZone(t *testing.T) {
	zone := time.Local
	time.Local = time.FixedZone("far", -8*3600)
	t.Cleanup(func() { time.Local = zone })
}

func localAsLocation(got time.Time, s string) {
	_, _ = time.ParseInLocation(time.DateOnly, s, time.Local) // want `b-test-time-utc: build test times in time.UTC or from the injected clock, not time.Local \(go.md test-time\)`
	_ = got.Location() == time.Local                          // want `b-test-time-utc: build test times in time.UTC or from the injected clock, not time.Local \(go.md test-time\)`
	_ = got.Location() != time.Local                          // want `b-test-time-utc: build test times in time.UTC or from the injected clock, not time.Local \(go.md test-time\)`
}

func takes(*time.Location) {}

func localElsewhere() {
	takes(time.Local)
	_ = time.Local.String()

	zone := time.Local
	_ = time.Now().In(zone)
}
