package findings

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/gaqzi/bjornstack/bs/internal/review"
	"github.com/gaqzi/bjornstack/bs/internal/sorting"
)

// movedBy is how many points a share moves to be named in the changes.
const movedBy = 10

// Compare sets the report, as built from runs and answers, against last, the
// report before it or the zero Report when there is none: it adds what each
// group had in all reports before to what it has now, lists the groups of last
// with no finding now, and says how each share changed. named are the keys of
// the named projects: an example of last is kept only when it is from one.
func (r *Report) Compare(last Report, named []string, runs []review.Run, answers []sorting.Answer) {
	of := reviewsOf(runs)
	saves := estimates(runs, answers)
	had := map[string]Row{}
	for _, row := range last.Groups {
		// The example is committed data: it is held to what an example is here
		// again.
		if slices.Contains(named, row.ExampleProject) && mayShow(row.ID, row.ExampleFixed) {
			row.Example = cut(oneLine(row.Example))
		} else {
			row.Example, row.ExampleProject, row.ExampleFixed = "", "", false
		}
		had[row.ID] = row
	}
	r.Previous = last.Name
	r.Rubric = merged(last.Rubric, r.Rubric)
	r.ReviewsSoFar = maps.Clone(of)
	for reviewer, reviews := range last.ReviewsSoFar {
		r.ReviewsSoFar[reviewer] += reviews
	}
	now := map[string]bool{}
	for i := range r.Groups {
		row := &r.Groups[i]
		now[row.ID] = true
		row.ReviewsSoFar, row.FindingsSoFar, row.EstimateUSD = row.Reviews, row.Findings, saves[row.ID]
		before, known := had[row.ID]
		if !known {
			row.New = last.Name != ""
			row.NoReviews = row.New && row.Of == 0
			row.NoShare = row.Of == 0

			continue
		}
		if row.Example == "" {
			row.Example, row.ExampleProject, row.ExampleFixed = before.Example, before.ExampleProject, before.ExampleFixed
		}
		row.ReviewsSoFar += before.ReviewsSoFar
		row.FindingsSoFar += before.FindingsSoFar
		row.EstimateUSD += before.EstimateUSD
		row.ProjectKeys = slices.Compact(slices.Sorted(slices.Values(
			slices.Concat(row.ProjectKeys, before.ProjectKeys))))
		row.against(before)
	}
	for _, row := range last.Groups {
		if !now[row.ID] {
			before := had[row.ID]
			r.Groups = append(r.Groups, carried(before, of[before.Reviewer]))
		}
	}
	slices.SortFunc(r.Groups, order)
}

// against says how the row's share changed from before, and keeps before as
// its share when its reviewer made no review.
func (r *Row) against(before Row) {
	r.Before = before.Percent
	switch {
	case r.Of == 0:
		r.NoReviews, r.Percent, r.NoShare = true, before.Percent, before.NoShare
	case before.NoShare:
		// This is the first share of the group, so it is new to the reader.
		r.New = true
	default:
		r.Change = r.Percent - before.Percent
	}
}

// carried is the row of a group of the last report that has no finding now,
// its reviewer having made of reviews.
func carried(before Row, of int) Row {
	row := Row{
		ID: before.ID, Reviewer: before.Reviewer, Title: before.Title, Sort: before.Sort, Of: of,
		ProjectKeys: before.ProjectKeys, ReviewsSoFar: before.ReviewsSoFar, FindingsSoFar: before.FindingsSoFar,
		EstimateUSD: before.EstimateUSD, Example: before.Example, ExampleProject: before.ExampleProject,
		ExampleFixed: before.ExampleFixed,
	}
	row.against(before)

	return row
}

// Built marks the groups whose guard last filed as one of the closed issues.
func (r *Report) Built(last Report, closed []string) {
	for _, guard := range last.Guards {
		if !slices.Contains(closed, guard.Issue) {
			continue
		}
		for i := range r.Groups {
			if r.Groups[i].ID == guard.Group {
				r.Groups[i].Built = true
			}
		}
	}
}

// Changes says what changed since the last report, and is empty when there is
// none. A reviewer with no review changed nothing.
func (r *Report) Changes() string {
	if r.Previous == "" {
		return ""
	}
	var text strings.Builder
	for _, row := range r.Groups {
		if row.NoReviews {
			continue
		}
		switch {
		case row.New:
			fmt.Fprintf(&text, "- new: %s\n", oneLine(row.Title))
		case math.Abs(float64(row.Change)) >= movedBy:
			fmt.Fprintf(&text, "- %s: %d%% to %d%%\n", oneLine(row.Title), row.Before, row.Percent)
		}
		if row.Built {
			fmt.Fprintf(&text, "- guard built: %s\n", oneLine(row.Title))
		}
	}
	if text.Len() == 0 {
		fmt.Fprintf(&text, "- nothing by %d points or more\n", movedBy)
	}

	return fmt.Sprintf("changed since %s:\n%s", r.Previous, text.String())
}

// since is what the row's cells of the share before and the change say.
func (r Row) since() (before, change string) {
	switch {
	case r.New:
		return "-", "new"
	case r.NoShare:
		before, change = "-", "-"
	case r.NoReviews:
		before, change = fmt.Sprintf("%d%%", r.Before), "-"
	default:
		before, change = fmt.Sprintf("%d%%", r.Before), strconv.Itoa(r.Change)
		if r.Change > 0 {
			change = "+" + change
		}
	}
	if r.Built {
		change += ", guard built"
	}

	return before, change
}
