package spend_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/spend"
	"github.com/gaqzi/bjornstack/bs/internal/transcript"
)

// written is a message of $3.00 written at the hour.
func written(id string, hour int) transcript.Message {
	m := sonnet(id)
	m.Time = at(hour)

	return m
}

func TestSummarize_counts_only_what_was_used_after_the_time_given(t *testing.T) {
	old := sub("s1", "bjornstack:scout", written("m3", 8))
	files := []transcript.File{own("s1", written("m1", 9), written("m2", 11)), old}

	got := spend.Summarize(files, []string{"/work/shop"}, []string{"/work/shop"}, prices(t), spend.Since(at(10)))

	require.Equal(t, spend.Summary{
		PricesDate: "2026-12-31", USD: 3, Main: 3,
		Models:      []spend.Model{{Name: "claude-sonnet-5-6", USD: 3, Tokens: 1_100_000}},
		ScoutLanded: at(8), After: spend.Span{Since: at(10), USD: 3, Sessions: 1},
		NamedProjects: []string{"/work/shop"}, Runs: map[string]float64{},
	}, got, "expected the spend of what is new, counted from the time given")
}

func TestSummarize_counts_nothing_used_after_the_time_it_counts_up_to(t *testing.T) {
	read := written("m1", 9)
	read.Tools = []transcript.ToolUse{readTool}
	session := own("s1", read, written("m2", 10), written("m3", 11))
	session.Results = []transcript.Result{{ToolUseID: "t1", Chars: 4000, After: 1}}
	files := []transcript.File{session, sub("s1", "bjornstack:scout", written("m4", 11))}

	got := spend.Summarize(files, []string{"/work/shop"}, []string{"/work/shop"}, prices(t), spend.Until(at(10)))

	require.Equal(t, spend.Summary{
		PricesDate: "2026-12-31", USD: 6, Main: 6,
		Models:        []spend.Model{{Name: "claude-sonnet-5-6", USD: 6, Tokens: 2_200_000}},
		Before:        spend.Span{Since: at(9), USD: 6, CarriedUSD: 0.004, Sessions: 1},
		NamedProjects: []string{"/work/shop"}, Runs: map[string]float64{},
	}, got, "expected the spend up to then, and no scout")
}

func TestSummarize_charges_no_lookup_carried_before_the_time_given_again(t *testing.T) {
	read := written("m1", 9)
	read.Tools = []transcript.ToolUse{readTool}
	session := own("s1", read, written("m2", 10), written("m3", 11))
	session.Results = []transcript.Result{{ToolUseID: "t1", Chars: 4000, After: 1}}

	got := spend.Summarize([]transcript.File{session}, []string{"/work/shop"}, nil, prices(t), spend.Since(at(10)))

	// The call at 10 wrote it to the cache; the one at 11 only reads it.
	require.InDelta(t, 0.0001, got.Before.CarriedUSD, 1e-12, "expected the later call alone charged")
}

func TestSummarize_splits_at_the_scout_time_it_is_given(t *testing.T) {
	files := []transcript.File{own("s1", written("m1", 9), written("m2", 11))}

	got := spend.Summarize(files, []string{"/work/shop"}, []string{"/work/shop"}, prices(t), spend.ScoutLandedAt(at(10)))

	require.Equal(t, at(10), got.ScoutLanded, "expected the time given")
	require.Equal(t, spend.Span{Since: at(9), USD: 3, Sessions: 1}, got.Before, "expected what was before it")
	require.Equal(t, spend.Span{Since: at(10), USD: 3, Sessions: 1}, got.After, "expected what was after it")
}

func TestSummary_CarryBefore_adds_the_figures_of_the_last_report(t *testing.T) {
	last := spend.Summary{Before: spend.Span{Since: at(1), USD: 1, Landed: 2, CarriedUSD: 3, Sessions: 4}}
	got := spend.Summary{Before: spend.Span{Since: at(5), USD: 10, Landed: 20, CarriedUSD: 30, Sessions: 40}}

	got.CarryBefore(last)

	require.Equal(t, spend.Summary{
		Before: spend.Span{Since: at(1), USD: 11, Landed: 22, CarriedUSD: 33, Sessions: 44},
	}, got, "expected the sums, from the start of the last")
}

func TestSummary_CarryBefore_says_what_was_not_known_of_before_alone(t *testing.T) {
	missing := spend.Span{NotKnown: "bd is missing", NotKnownIn: "shop"}
	failed := spend.Span{NotKnown: "bd failed", NotKnownIn: "web"}
	cases := []struct {
		name      string
		now, want spend.Span
	}{
		// The last one's project may not be named now.
		{name: "keeps that the last did not know, not where", want: spend.Span{NotKnown: "bd is missing"}},
		{name: "says what is not known now first", now: failed, want: failed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := spend.Summary{Before: c.now}

			got.CarryBefore(spend.Summary{Before: missing, After: missing})

			require.Equal(t, spend.Summary{Before: c.want}, got, "expected why before is short")
		})
	}
}
