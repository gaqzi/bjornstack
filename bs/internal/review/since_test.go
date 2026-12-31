package review_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/review"
)

func TestCollection_Between_keeps_only_the_reports_written_between_two_times(t *testing.T) {
	at := func(hour int) time.Time { return time.Date(2026, 3, 1, hour, 0, 0, 0, time.UTC) }
	old := review.Report{Time: at(10), Text: "old", Kind: review.First}
	fix := review.Report{Time: at(11), Text: "fix", Kind: review.FixRound}
	fresh := review.Report{Time: at(12), Text: "fresh", Kind: review.First}
	later := review.Report{Time: at(13), Text: "later", Kind: review.FixRound}
	given := review.Collection{
		Runs: []review.Run{
			{ID: "a1", Reports: []review.Report{old, fix}},
			{ID: "a2", Reports: []review.Report{old}},
			{ID: "a3", Reports: []review.Report{fresh, later}},
		},
		Reviews: 3, FixRounds: 2, Headless: 2,
	}

	got := given.Between(at(10), at(12))

	require.Equal(t, review.Collection{
		Runs: []review.Run{
			{ID: "a1", Reports: []review.Report{fix}},
			{ID: "a3", Reports: []review.Report{fresh}},
		},
		Reviews: 1, FixRounds: 1, Headless: 2,
	}, got, "expected what was written between, a fix round still one")
}
