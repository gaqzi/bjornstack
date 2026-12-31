package findings

import (
	"cmp"
	"fmt"
	"maps"
	"slices"

	"github.com/gaqzi/bjornstack/bs/internal/sorting"
)

// RubricRow is what the reviews of one reviewer found in changes of one kind,
// and the model that such a change needs going by it.
type RubricRow struct {
	Reviewer string `json:"reviewer"`
	Touches  string `json:"touches"`
	// Tool, Sonnet and Opus are how many findings are in a group of the sort.
	Tool    int          `json:"tool"`
	Sonnet  int          `json:"sonnet"`
	Opus    int          `json:"opus"`
	Groups  []GroupCount `json:"groups"`
	Verdict string       `json:"verdict"`
	// IDs are those of the row's findings: the run's id, # and which of the
	// run's findings it is.
	IDs []string `json:"findings"`
	// FixRoundOpus are those of the opus findings that only a fix round
	// raised: they are counted nowhere and make the row need Opus.
	FixRoundOpus []string `json:"fix_round_opus_findings,omitempty"`
}

// GroupCount is how many of a row's findings are in a group.
type GroupCount struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Findings int    `json:"findings"`
}

// enoughToSay is how many findings a row needs before a smaller model is
// drafted for it.
const enoughToSay = 5

// rubric is the rows of the rubric while they are counted, by reviewer and
// label.
type rubric map[[2]string]*RubricRow

// add counts the finding called id, of a change the reviewer reviewed, in
// group.
func (r rubric) add(reviewer, id string, group sorting.Group, finding sorting.Finding) {
	row := r.row(reviewer, finding.Touches)
	switch group.Sort {
	case sorting.Tool:
		row.Tool++
	case sorting.Sonnet:
		row.Sonnet++
	case sorting.Opus:
		row.Opus++
	}
	row.count(GroupCount{ID: group.ID, Title: group.Title, Findings: 1})
	row.IDs = append(row.IDs, id)
}

// row returns the row of the reviewer and label, a new one when there is none.
func (r rubric) row(reviewer, touches string) *RubricRow {
	key := [2]string{reviewer, touches}
	row, ok := r[key]
	if !ok {
		row = &RubricRow{Reviewer: reviewer, Touches: touches}
		r[key] = row
	}

	return row
}

// count adds the findings of more to those the row has in its group.
func (r *RubricRow) count(more GroupCount) {
	i := slices.IndexFunc(r.Groups, func(g GroupCount) bool { return g.ID == more.ID })
	if i < 0 {
		r.Groups = append(r.Groups, more)

		return
	}
	r.Groups[i].Findings += more.Findings
}

// merged returns the rows of the last report with those of this one added, as
// a later report counts only what is new.
func merged(last, now []RubricRow) []RubricRow {
	all := rubric{}
	for _, part := range slices.Concat(last, now) {
		row := all.row(part.Reviewer, part.Touches)
		row.Tool += part.Tool
		row.Sonnet += part.Sonnet
		row.Opus += part.Opus
		row.IDs = append(row.IDs, part.IDs...)
		row.FixRoundOpus = append(row.FixRoundOpus, part.FixRoundOpus...)
		for _, group := range part.Groups {
			row.count(group)
		}
	}

	return all.rows()
}

// rows returns the rows with their verdicts, by reviewer and then label.
func (r rubric) rows() []RubricRow {
	keys := slices.SortedFunc(maps.Keys(r), func(a, b [2]string) int {
		return cmp.Or(cmp.Compare(a[0], b[0]), cmp.Compare(a[1], b[1]))
	})
	rows := make([]RubricRow, 0, len(keys))
	for _, key := range keys {
		row := *r[key]
		slices.SortFunc(row.Groups, func(a, b GroupCount) int { return cmp.Compare(a.ID, b.ID) })
		row.Verdict = row.verdict()
		rows = append(rows, row)
	}

	return rows
}

// verdict is the first that fits the row.
func (r RubricRow) verdict() string {
	switch {
	case r.Opus > 0 || len(r.FixRoundOpus) > 0:
		return "Opus"
	case len(r.IDs) < enoughToSay:
		return "too few to say"
	}

	return "Sonnet"
}

// findingID is the id of the n-th finding of the run.
func findingID(run string, n int) string {
	return fmt.Sprintf("%s#%d", run, n)
}
