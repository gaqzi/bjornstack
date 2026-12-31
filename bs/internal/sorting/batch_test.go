package sorting_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/review"
	"github.com/gaqzi/bjornstack/bs/internal/sorting"
)

// run is a run with a review of length characters, made at hour.
func run(id, session, reviewer string, hour, length int) review.Run {
	return review.Run{
		ID: id, Session: session, Reviewer: reviewer,
		Reports: []review.Report{{
			Time: time.Date(2026, 3, 1, hour, 0, 0, 0, time.UTC), Text: strings.Repeat("é", length), Kind: review.First,
		}},
	}
}

// ids are the ids of the runs of each batch.
func ids(batches []sorting.Batch) [][]string {
	all := make([][]string, 0, len(batches))
	for _, batch := range batches {
		var in []string
		for _, r := range batch.Runs {
			in = append(in, r.ID)
		}
		all = append(all, in)
	}

	return all
}

func TestBatches_holds_each_reports_number_kind_and_text(t *testing.T) {
	given := run("a1", "s1", "spec", 10, 1)
	given.Reports = append(given.Reports, review.Report{Text: "Fixed.", Kind: review.FixRound})

	given.CoordinatorMessages, given.Notes = []string{"Not fixing 1."}, []string{"bd note dk-1 deferred"}

	got := sorting.Batches([]review.Run{given})

	require.Equal(t, []sorting.Batch{{
		Notes: []sorting.Note{{Number: 1, Text: "bd note dk-1 deferred"}},
		Runs: []sorting.Run{{
			ID: "a1", Reviewer: "spec", Session: "s1",
			Reports: []sorting.Report{
				{Number: 1, Kind: review.First, Text: "é"},
				{Number: 2, Kind: review.FixRound, Text: "Fixed."},
			},
			CoordinatorMessages: []string{"Not fixing 1."}, Notes: []int{1},
		}},
	}}, got, "expected what a sorter needs of the run")
}

func TestBatches_gives_a_note_of_several_runs_once_in_each_batch(t *testing.T) {
	with := func(r review.Run, notes ...string) review.Run {
		r.Notes = notes

		return r
	}

	got := sorting.Batches([]review.Run{
		with(run("a1", "s1", "spec", 10, 1), "must 1", "must 2"),
		with(run("a2", "s1", "quality", 11, 1), "must 2", "must 3"),
		with(run("a3", "s2", "spec", 12, 60_000), "must 2"),
	})

	require.Len(t, got, 2, "expected two batches")
	require.Equal(t,
		[]sorting.Note{{Number: 1, Text: "must 1"}, {Number: 2, Text: "must 2"}, {Number: 3, Text: "must 3"}},
		got[0].Notes, "expected each once")
	require.Equal(t, [][]int{{1, 2}, {2, 3}}, [][]int{got[0].Runs[0].Notes, got[0].Runs[1].Notes},
		"expected each run to name its own")
	require.Equal(t, []sorting.Note{{Number: 1, Text: "must 2"}}, got[1].Notes, "expected a batch to hold its own")
}

func TestBatches_keeps_a_sessions_reviewer_together_within_60000_characters(t *testing.T) {
	cases := []struct {
		name string
		runs []review.Run
		want [][]string
	}{
		{
			name: "holds 60000 characters in one",
			runs: []review.Run{run("a1", "s1", "spec", 10, 30_000), run("a2", "s2", "spec", 11, 30_000)},
			want: [][]string{{"a1", "a2"}},
		},
		{
			name: "makes two of three sessions of 25000",
			runs: []review.Run{
				run("a1", "s1", "spec", 10, 25_000), run("a2", "s2", "spec", 11, 25_000),
				run("a3", "s3", "spec", 12, 25_000),
			},
			want: [][]string{{"a1", "a2"}, {"a3"}},
		},
		{
			name: "starts another at 60001",
			runs: []review.Run{run("a1", "s1", "spec", 10, 30_000), run("a2", "s2", "spec", 11, 30_001)},
			want: [][]string{{"a1"}, {"a2"}},
		},
		{
			name: "moves all runs of a session and reviewer together",
			runs: []review.Run{
				run("a1", "s1", "spec", 10, 30_000),
				run("a2", "s2", "spec", 11, 20_000), run("a3", "s2", "spec", 12, 20_000),
			},
			want: [][]string{{"a1"}, {"a2", "a3"}},
		},
		{
			name: "takes those too long for one as a batch alone",
			runs: []review.Run{
				run("a1", "s1", "spec", 9, 10),
				run("a2", "s2", "spec", 10, 40_000), run("a3", "s2", "spec", 11, 40_000),
				run("a4", "s3", "spec", 12, 10),
			},
			want: [][]string{{"a1"}, {"a2", "a3"}, {"a4"}},
		},
		{
			name: "goes by the oldest report of those kept together",
			runs: []review.Run{
				run("a1", "s1", "spec", 10, 40_000),
				run("a2", "s2", "spec", 12, 20_000), run("a3", "s2", "spec", 9, 20_000),
			},
			want: [][]string{{"a2", "a3"}, {"a1"}},
		},
		{
			name: "takes the oldest first, so that new work is added at the end",
			runs: []review.Run{run("a2", "s1", "spec", 11, 40_000), run("a1", "s2", "spec", 10, 40_000)},
			want: [][]string{{"a1"}, {"a2"}},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := sorting.Batches(c.runs)

			require.Equal(t, c.want, ids(got), "expected the batches")
		})
	}
}
