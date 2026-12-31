// Package sorting is what goes to a sorter and what comes back: the batches
// the runs are handed over in, and the check that an answer sorts one. It
// holds no rule on how a finding is judged.
package sorting

import (
	"cmp"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/gaqzi/bjornstack/bs/internal/review"
)

// Report is one report of a run, as a sorter reads it.
type Report struct {
	// Number counts the run's reports from one.
	Number int         `json:"number"`
	Kind   review.Kind `json:"kind"`
	Text   string      `json:"text"`
}

// Run is one run, as a sorter reads it.
type Run struct {
	ID       string   `json:"id"`
	Reviewer string   `json:"reviewer"`
	Reports  []Report `json:"reports"`
}

// Batch is what one sorter is given.
type Batch struct {
	Runs []Run `json:"runs"`
}

// limit is how many characters of report text a batch holds.
const limit = 60_000

// together is the runs of one session and reviewer.
type together struct {
	session, reviewer string
	first             time.Time
	runs              []Run
	length            int
}

// Batches puts runs, each with a report, into batches. All runs of a session
// and reviewer are in one, and are a batch alone when longer than one holds.
// The oldest come first, so that runs made later leave the batches before
// them as they were.
func Batches(runs []review.Run) []Batch {
	var batches []Batch
	length := 0
	for _, unit := range units(runs) {
		if len(batches) == 0 || length+unit.length > limit {
			batches, length = append(batches, Batch{}), 0
		}
		last := &batches[len(batches)-1]
		last.Runs = append(last.Runs, unit.runs...)
		length += unit.length
	}

	return batches
}

// units returns the runs of each session and reviewer, the oldest first.
func units(runs []review.Run) []*together {
	var all []*together
	found := map[[2]string]*together{}
	for _, run := range runs {
		key := [2]string{run.Session, run.Reviewer}
		unit, ok := found[key]
		if !ok {
			unit = &together{session: run.Session, reviewer: run.Reviewer, first: run.Reports[0].Time}
			found[key], all = unit, append(all, unit)
		}
		unit.add(run)
	}
	slices.SortFunc(all, func(a, b *together) int {
		return cmp.Or(a.first.Compare(b.first), cmp.Compare(a.session, b.session), cmp.Compare(a.reviewer, b.reviewer))
	})

	return all
}

func (t *together) add(run review.Run) {
	given := Run{ID: run.ID, Reviewer: run.Reviewer}
	for i, report := range run.Reports {
		given.Reports = append(given.Reports, Report{Number: i + 1, Kind: report.Kind, Text: report.Text})
		t.length += utf8.RuneCountInString(report.Text)
		if report.Time.Before(t.first) {
			t.first = report.Time
		}
	}
	t.runs = append(t.runs, given)
}
