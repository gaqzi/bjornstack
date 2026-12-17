package good_test

import (
	"testing"
	"time"

	"example.com/guards/forbidigo/good"
	"example.com/guards/forbidigo/good/clock"
	"github.com/stretchr/testify/require"
)

func TestIsExpired(t *testing.T) {
	now := clock.Fixed(time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC))

	got := good.IsExpired(now, time.Date(2026, 12, 15, 11, 0, 0, 0, time.UTC))

	require.True(t, got, "expected an hour-old deadline to have passed")
}
