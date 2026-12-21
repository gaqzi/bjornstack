package good_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/ruleguard/good"
)

func TestParseHeader_Empty(t *testing.T) {
	err := good.ParseHeader("")

	require.ErrorIs(t, err, good.ErrBadHeader)
}

func TestDeadline_UTC(t *testing.T) {
	deadline := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)

	require.Equal(t, time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC), deadline)
}

func TestDeadline_PinnedZone(t *testing.T) {
	zone := time.Local
	time.Local = time.FixedZone("far", -8*3600)
	t.Cleanup(func() { time.Local = zone })

	require.Equal(t, "far", time.Local.String())
}
