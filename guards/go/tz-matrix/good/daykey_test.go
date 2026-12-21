package good_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/tz-matrix/good"
)

func TestDayKey_LateEveningUTC(t *testing.T) {
	moment := time.Date(2026, 12, 15, 23, 30, 0, 0, time.UTC).Unix()

	got := good.DayKey(moment)

	require.Equal(t, "2026-12-15", got)
}

func TestDayKey_EarlyMorningUTC(t *testing.T) {
	moment := time.Date(2026, 12, 16, 0, 30, 0, 0, time.UTC).Unix()

	got := good.DayKey(moment)

	require.Equal(t, "2026-12-16", got)
}
