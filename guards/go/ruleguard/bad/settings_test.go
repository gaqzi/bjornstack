package bad_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/ruleguard/bad"
)

// b-err-text-compare, guards/go/catalog.md; languages/go.md
// err-test-identity: compares the error's text.
func TestParseHeader_Empty(t *testing.T) {
	err := bad.ParseHeader("")

	require.Equal(t, "bad header: empty", err.Error())
}

// b-test-time-utc, guards/go/catalog.md; languages/go.md test-time:
// a zone other than UTC, and time.Local.
func TestDeadline_Zones(t *testing.T) {
	stockholm, err := time.LoadLocation("Europe/Stockholm")
	require.NoError(t, err)

	local := time.Date(2026, 12, 15, 9, 0, 0, 0, time.Local)
	inZone := time.Date(2026, 12, 15, 9, 0, 0, 0, stockholm)

	require.Equal(t, local.Hour(), inZone.Hour())
}

// b-test-time-utc, guards/go/catalog.md; languages/go.md test-time:
// time.Local read as a zone.
func TestDeadline_NowInLocal(t *testing.T) {
	_ = time.Now().In(time.Local)
}
