package bad_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/tz-matrix/bad"
)

// b-tz-matrix: 23:30 UTC is already the next day east of UTC
// (Pacific/Auckland), so this passes only when the machine runs in UTC.
func TestDayKey_LateEveningUTC(t *testing.T) {
	moment := time.Date(2026, 12, 15, 23, 30, 0, 0, time.UTC).Unix()

	got := bad.DayKey(moment)

	require.Equal(t, "2026-12-15", got)
}

// b-tz-matrix: 00:30 UTC is still the day before west of UTC
// (America/Los_Angeles), so this passes only when the machine runs in UTC.
func TestDayKey_EarlyMorningUTC(t *testing.T) {
	moment := time.Date(2026, 12, 16, 0, 30, 0, 0, time.UTC).Unix()

	got := bad.DayKey(moment)

	require.Equal(t, "2026-12-16", got)
}
