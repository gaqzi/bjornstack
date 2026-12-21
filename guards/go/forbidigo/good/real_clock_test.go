package good_test

import (
	"testing"
	"time"

	"github.com/gaqzi/bjornstack/guards/go/forbidigo/good"
	"github.com/stretchr/testify/require"
)

// fixedClock is a clock stopped at one instant.
type fixedClock time.Time

func (f fixedClock) Now() time.Time { return time.Time(f) }

func TestIsExpired(t *testing.T) {
	now := fixedClock(time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC))

	got := good.IsExpired(now, time.Date(2026, 12, 15, 11, 0, 0, 0, time.UTC))

	require.True(t, got, "expected an hour-old deadline to have passed")
}
