package clock_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/clock"
)

func TestClock_Now_tells_the_time_in_UTC(t *testing.T) {
	before := time.Now()

	got := clock.Clock{}.Now()

	require.WithinRange(t, got, before, time.Now(), "expected the time it is")
	require.Equal(t, time.UTC, got.Location(), "expected it in UTC")
}
