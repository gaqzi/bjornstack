package findings_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/findings"
	"github.com/gaqzi/bjornstack/bs/internal/review"
	"github.com/gaqzi/bjornstack/bs/internal/sorting"
)

// before is a report of before with these rows, after 4 quality reviews.
func before(rows ...findings.Row) findings.Report {
	return findings.Report{Name: "2026-02-01", Groups: rows, ReviewsSoFar: map[string]int{"quality": 4}}
}

// half is the row of a group that 2 of 4 quality reviews had.
func half(words string) findings.Row {
	g := group(words)

	return findings.Row{
		ID: g.ID, Reviewer: "quality", Title: g.Title, Sort: g.Sort, Percent: 50,
		ReviewsSoFar: 2, FindingsSoFar: 3, EstimateUSD: 7, ProjectKeys: []string{"other"},
	}
}

// compared is the report of four quality reviews, with a finding in names in
// the first of them, set against last.
func compared(last findings.Report) findings.Report {
	runs := ours()
	runs[0].USD = 5
	answers := answered([]sorting.Group{group("names")}, found("a1", "names"))
	got := findings.Build(runs, answers, time.UTC)
	got.Compare(last, []string{here}, runs, answers)

	return got
}

func TestReport_Compare_shows_the_change_and_counts_over_all_reports(t *testing.T) {
	got := compared(before(half("names")))

	require.Equal(t, []findings.Row{{
		ID: "quality/names", Reviewer: "quality", Title: "Title of names", Sort: "tool",
		Findings: 1, Reviews: 1, Of: 4, Percent: 25, FileTypes: []string{"none"},
		ProjectKeys: []string{here, "other"}, ReviewsSoFar: 3, FindingsSoFar: 4, EstimateUSD: 12,
		Before: 50, Change: -25,
	}}, got.Groups, "expected the row against the last")
	require.Equal(t, map[string]int{"quality": 8}, got.ReviewsSoFar, "expected the reviews of all reports")
}

func TestReport_Compare_lists_a_group_with_no_finding_now(t *testing.T) {
	got := compared(before(half("gone"), half("names")))

	require.Len(t, got.Groups, 2, "expected both")
	require.Equal(t, findings.Row{
		ID: "quality/gone", Reviewer: "quality", Title: "Title of gone", Sort: "tool", Of: 4,
		ProjectKeys: []string{"other"}, ReviewsSoFar: 2, FindingsSoFar: 3, EstimateUSD: 7,
		Before: 50, Change: -50,
	}, got.Groups[1], "expected it with no share")
}

func TestReport_Compare_keeps_the_share_of_a_reviewer_with_no_review(t *testing.T) {
	spec := half("names")
	spec.ID, spec.Reviewer = "spec/names", "spec"

	got := compared(before(spec))

	spec.Before, spec.NoReviews = 50, true
	require.Equal(t, spec, got.Groups[1], "expected its last share and no change")
}

func TestReport_Compare_says_that_a_new_groups_reviewer_made_no_review(t *testing.T) {
	spec := run("s1", "x")
	spec.Reviewer = "spec"
	spec.Reports[0].Kind = review.FixRound
	runs := append(ours(), spec)
	answers := answered([]sorting.Group{{ID: "spec/gap", Title: "Title of gap", Sort: "tool"}},
		sorting.Finding{Run: "s1", Report: 1, Group: "spec/gap", Severity: "must"})
	got := findings.Build(runs, answers, time.UTC)
	last := before()

	got.Compare(last, []string{here}, runs, answers)

	require.Len(t, got.Groups, 1, "expected the group")
	require.True(t, got.Groups[0].NoReviews, "expected no reviews said")
	require.Equal(t, "changed since 2026-02-01:\n- nothing by 10 points or more\n", got.Changes(),
		"expected it left out of the summary")
}

// unshared is the report after one in which the spec reviewer made no review
// and yet had a new group, with a spec review now when reviewed.
func unshared(reviewed bool) findings.Report {
	fix := run("s1", "x")
	fix.Reviewer, fix.Reports[0].Kind = "spec", review.FixRound
	gap := sorting.Group{ID: "spec/gap", Title: "Title of gap", Sort: "tool"}
	inFix := sorting.Finding{Run: "s1", Report: 1, Group: gap.ID, Severity: "must"}
	firstRuns, firstAnswers := []review.Run{fix}, answered([]sorting.Group{gap}, inFix)
	first := findings.Build(firstRuns, firstAnswers, time.UTC)
	first.Compare(findings.Report{}, nil, firstRuns, firstAnswers)
	first.Name = "2026-02-01"

	now := run("s2", "x")
	now.Reviewer = "spec"
	if !reviewed {
		now.Reports[0].Kind = review.FixRound
	}
	runs := []review.Run{now}
	answers := answered([]sorting.Group{gap},
		sorting.Finding{Run: "s2", Report: 1, Group: gap.ID, Severity: "must"})
	got := findings.Build(runs, answers, time.UTC)
	got.Compare(first, nil, runs, answers)

	return got
}

func TestReport_Compare_compares_with_no_share_of_a_group_that_never_had_one(t *testing.T) {
	cases := []struct {
		name           string
		reviewed       bool
		row, changesTo string
	}{
		{
			name: "lists it as new with its first share", reviewed: true,
			row: "| 1 of 1, 100% | - | new |", changesTo: "- new: Title of gap\n",
		},
		{
			name: "has none to keep with no review again",
			row:  "| no reviews | - | - |", changesTo: "- nothing by 10 points or more\n",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := unshared(c.reviewed)

			require.Contains(t, got.Markdown(), c.row, "expected no share before")
			require.Equal(t, "changed since 2026-02-01:\n"+c.changesTo, got.Changes(), "expected what changed")
		})
	}
}

func TestReport_Compare_keeps_the_last_reports_example_with_none_now(t *testing.T) {
	const example = "the example of before"
	cases := []struct {
		name, words, of, example, want string
	}{
		{name: "keeps it for a group with a finding now", words: "names", of: here, example: example, want: example},
		{name: "keeps it for a group with none", words: "gone", of: here, example: example, want: example},
		{name: "drops that of a project not named now", words: "names", of: "other", example: example},
		{name: "drops it of a group with none, too", words: "gone", of: "other", example: example},
		{
			name: "holds it to one line and an example's length", words: "gone", of: here,
			example: "the example\nof before " + strings.Repeat("x", 200),
			want:    "the example of before " + strings.Repeat("x", 178),
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			row := half(c.words)
			row.Example, row.ExampleProject = c.example, c.of

			got := compared(before(row))

			i := slices.IndexFunc(got.Groups, func(r findings.Row) bool { return r.ID == row.ID })
			require.Equal(t, c.want, got.Groups[i].Example, "expected the example")
		})
	}
}

func TestReport_Compare_carries_a_security_example_only_of_a_fixed_finding(t *testing.T) {
	cases := []struct {
		name  string
		fixed bool
		want  string
	}{
		{name: "carries one said to be of a fixed finding", fixed: true, want: "the example of before"},
		{name: "drops one that is not"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			row := half("leak")
			row.ID, row.Reviewer = "security/leak", "security"
			row.Example, row.ExampleProject, row.ExampleFixed = "the example of before", here, c.fixed

			got := compared(before(row))

			require.Equal(t, c.want, got.Groups[1].Example, "expected the example")
		})
	}
}

func TestReport_Compare_shows_this_periods_example_over_the_last_reports(t *testing.T) {
	runs := ours()
	finding := found("a1", "names")
	finding.Text = runs[0].Reports[0].Text
	answers := answered([]sorting.Group{group("names")}, finding)
	got := findings.Build(runs, answers, time.UTC)
	row := half("names")
	row.Example, row.ExampleProject = "the example of before", "other"

	got.Compare(before(row), []string{here, "other"}, runs, answers)

	require.Equal(t, finding.Text, got.Groups[0].Example, "expected the new one")
	require.Equal(t, here, got.Groups[0].ExampleProject, "expected its project")
}

func TestReport_Built_marks_only_the_group_whose_issue_was_closed(t *testing.T) {
	last := before(half("gone"), half("names"))
	last.Guards = []findings.Guard{
		{Group: "quality/gone", Issue: "dk-1"}, {Group: "quality/names", Issue: "dk-2"},
	}
	got := compared(last)

	got.Built(last, []string{"dk-1"})

	require.Len(t, got.Groups, 2, "expected both")
	require.Equal(t, []bool{false, true}, []bool{got.Groups[0].Built, got.Groups[1].Built}, "expected one marked")
}

func TestReport_Compare_marks_a_group_the_last_did_not_have_as_new(t *testing.T) {
	cases := []struct {
		name string
		last findings.Report
		want bool
	}{
		{name: "marks one the last did not have", last: before(), want: true},
		{name: "marks none with nothing before"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := compared(c.last)

			require.Equal(t, c.want, got.Groups[0].New, "expected the mark")
		})
	}
}

func TestReport_Propose_counts_the_reviews_of_all_reports(t *testing.T) {
	got := compared(before(half("names")))

	got.Propose(here)

	require.Equal(t, []findings.Guard{{
		Group: "quality/names", Title: "Title of names", Reviews: 3, Of: 8, Findings: 4, EstimateUSD: 12,
	}}, got.Guards, "expected a guard for 2 reviews before and 1 now")
}

// filed is a report of before whose guard of names is the issue dk-1.
func filed() findings.Report {
	last := before(half("names"))
	last.Guards = []findings.Guard{{Group: "quality/names", Issue: "dk-1"}}

	return last
}

func TestReport_Built_marks_a_group_whose_issue_was_closed(t *testing.T) {
	cases := []struct {
		name, closed string
		want         bool
	}{
		{name: "marks the group of a closed issue", closed: "dk-1", want: true},
		{name: "passes another issue", closed: "dk-2"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := compared(filed())

			got.Built(filed(), []string{c.closed})

			require.Equal(t, c.want, got.Groups[0].Built, "expected the mark")
		})
	}
}

// changed is a report against one of before with a row of each kind.
func changed() findings.Report {
	return findings.Report{Previous: "2026-02-01", Groups: []findings.Row{
		{Title: "Down", Of: 4, Percent: 20, Before: 50, Change: -30},
		{Title: "Up ten", Of: 4, Percent: 60, Before: 50, Change: 10},
		{Title: "Up nine", Of: 4, Percent: 59, Before: 50, Change: 9},
		{Title: "Fresh", Of: 4, Percent: 25, New: true},
		{Title: "Unreviewed", Percent: 50, Before: 50, NoReviews: true},
		{Title: "Unreviewed and new", New: true, NoReviews: true},
		{Title: "Guarded", Of: 4, Percent: 50, Before: 50, Built: true},
	}}
}

func TestReport_Changes_says_what_moved_what_is_new_and_what_got_a_guard(t *testing.T) {
	report := changed()

	got := report.Changes()

	require.Equal(t, `changed since 2026-02-01:
- Down: 50% to 20%
- Up ten: 50% to 60%
- new: Fresh
- guard built: Guarded
`, got, "expected what changed")
}

func TestReport_Changes_says_when_nothing_did(t *testing.T) {
	report := findings.Report{Previous: "2026-02-01"}

	got := report.Changes()

	require.Equal(t, "changed since 2026-02-01:\n- nothing by 10 points or more\n", got, "expected it said")
}

func TestReport_Markdown_shows_each_row_against_the_last_report(t *testing.T) {
	given := changed()
	given.BuiltNotKnown = "bd is missing"

	got := given.Markdown()

	assertLines(t, got, []string{
		"| Finding | Reviewer | Sort | Findings | Reviews | Share before | Change | Fix-round findings " +
			"| Fixed | Let go | Unknown | File types | Example |",
		"| Down |  |  | 0 | 0 of 4, 20% | 50% | -30 | 0 | 0 | 0 | 0 |  | none from a named project |",
		"| Up ten |  |  | 0 | 0 of 4, 60% | 50% | +10 | 0 | 0 | 0 | 0 |  | none from a named project |",
		"| Fresh |  |  | 0 | 0 of 4, 25% | - | new | 0 | 0 | 0 | 0 |  | none from a named project |",
		"| Unreviewed |  |  | 0 | no reviews | 50% | - | 0 | 0 | 0 | 0 |  | none from a named project |",
		"| Guarded |  |  | 0 | 0 of 4, 50% | 50% | 0, guard built | 0 | 0 | 0 | 0 |  | none from a named project |",
		"Guards built: not known: bd is missing",
	})
}

// assertLines says that each of lines is a line of text.
func assertLines(t *testing.T, text string, lines []string) {
	t.Helper()
	for _, line := range lines {
		require.Contains(t, text, "\n"+line+"\n", "expected the line")
	}
}
