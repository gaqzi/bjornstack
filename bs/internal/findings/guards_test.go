package findings_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/findings"
	"github.com/gaqzi/bjornstack/bs/internal/review"
	"github.com/gaqzi/bjornstack/bs/internal/sorting"
)

// here is the key of the project the report is made in.
const here = "0123456789ab"

// ours are four quality reviews of the project the report is made in.
func ours() []review.Run {
	runs := four()
	for i := range runs {
		runs[i].ProjectKey = here
	}

	return runs
}

// namesIn is a finding of the group names in each of the runs.
func namesIn(runs []string) []sorting.Finding {
	all := make([]sorting.Finding, 0, len(runs))
	for _, id := range runs {
		all = append(all, found(id, "names"))
	}

	return all
}

// of gives the first runs the keys of their projects.
func of(runs []review.Run, keys []string) []review.Run {
	for i, key := range keys {
		runs[i].ProjectKey = key
	}

	return runs
}

// proposed is what the report of runs and answers proposes.
func proposed(runs []review.Run, answers []sorting.Answer) []findings.Guard {
	report := findings.Build(runs, answers, time.UTC)
	report.Compare(findings.Report{}, nil, runs, answers)
	report.Propose(here)

	return report.Guards
}

func TestReport_Propose_proposes_a_tool_group_that_3_reviews_report(t *testing.T) {
	sonnet := group("names")
	sonnet.Sort = "sonnet"
	cases := []struct {
		name  string
		group sorting.Group
		in    []string
		want  int
	}{
		{name: "proposes one in 3 reviews", group: group("names"), in: []string{"a1", "a2", "a3"}, want: 1},
		{name: "passes one in 2 reviews", group: group("names"), in: []string{"a1", "a2", "a2"}},
		{name: "passes one a tool cannot catch", group: sonnet, in: []string{"a1", "a2", "a3"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := proposed(ours(), answered([]sorting.Group{c.group}, namesIn(c.in)...))

			require.Len(t, got, c.want, "expected the proposed guards")
		})
	}
}

func TestReport_Propose_goes_on_past_a_group_with_a_higher_share_that_no_tool_can_catch(t *testing.T) {
	wide := group("wide")
	wide.Sort = "sonnet"
	all := append(namesIn([]string{"a1", "a2", "a3"}),
		found("a1", "wide"), found("a2", "wide"), found("a3", "wide"), found("a4", "wide"))

	got := proposed(ours(), answered([]sorting.Group{group("names"), wide}, all...))

	require.Len(t, got, 1, "expected the tool group")
	require.Equal(t, "quality/names", got[0].Group, "expected the tool group")
}

func TestReport_Finish_gives_each_guard_its_own_outcome_past_one_of_another_project(t *testing.T) {
	report := findings.Report{Guards: []findings.Guard{
		{Group: "quality/theirs", OtherProject: true}, {Group: "quality/a"}, {Group: "quality/b"},
	}}

	err := report.Finish([]findings.Outcome{{Group: "quality/b", Issue: "dk-2"}, {Group: "quality/a", Issue: "dk-1"}})

	require.NoError(t, err)
	require.Equal(t, []findings.Guard{
		{Group: "quality/theirs", OtherProject: true}, {Group: "quality/a", Issue: "dk-1"},
		{Group: "quality/b", Issue: "dk-2"},
	}, report.Guards, "expected each on its guard")
}

func TestReport_Propose_says_what_each_guard_holds_and_would_save(t *testing.T) {
	runs := ours()
	runs[0].USD, runs[1].USD, runs[2].USD = 4, 1, 2
	runs[2].Reports = append(runs[2].Reports, review.Report{Text: "Another must.", Kind: review.FixRound})
	runs[3].USD = 100
	runs[3].Reports = []review.Report{{Text: "A must.", Kind: review.FixRound}}
	again := found("a3", "names")
	again.Report = 2
	story := sorting.Finding{Run: "a2", Report: 1, Severity: "must", Story: true}
	first := found("a1", "names")
	first.Text = "x"
	answers := answered([]sorting.Group{group("names"), group("other")},
		first, found("a1", "other"), found("a2", "names"), story, found("a3", "names"), again,
		found("a4", "names"), found("a4", "other"), found("a4", "other"), found("a4", "other"),
	)

	got := proposed(runs, answers)

	require.Equal(t, []findings.Guard{{
		Group: "quality/names", Title: "Title of names", Reviews: 3, Of: 3, Findings: 3,
		// 4 of 1 in 2, 1 of 1 in 1, 2 of 2 in 2 and 100 of 1 in 4.
		EstimateUSD: 30, Example: "x",
	}}, got, "expected the guard")
}

func TestReport_Propose_puts_the_highest_estimate_first(t *testing.T) {
	runs := ours()
	runs[3].USD = 5
	answers := answered([]sorting.Group{group("a"), group("b")},
		found("a1", "a"), found("a2", "a"), found("a3", "a"),
		found("a2", "b"), found("a3", "b"), found("a4", "b"),
	)

	got := proposed(runs, answers)

	require.Len(t, got, 2, "expected both")
	require.Equal(t, "quality/b", got[0].Group, "expected the one that saves most first")
}

// twoGuards is a report with a guard to check and one of another project.
func twoGuards() findings.Report {
	return findings.Report{Guards: []findings.Guard{
		{Group: "quality/names", Title: "Title of names"},
		{Group: "quality/theirs", Title: "Title of theirs", OtherProject: true},
	}}
}

func TestReport_Finish_takes_what_came_of_each_guard(t *testing.T) {
	cases := []struct {
		name    string
		outcome findings.Outcome
		want    findings.Guard
	}{
		{
			name: "takes an issue", outcome: findings.Outcome{Group: "quality/names", Issue: "dk-1"},
			want: findings.Guard{Group: "quality/names", Title: "Title of names", Issue: "dk-1"},
		},
		{
			name: "takes a guard in use", outcome: findings.Outcome{Group: "quality/names", InUse: "errcheck"},
			want: findings.Guard{Group: "quality/names", Title: "Title of names", InUse: "errcheck"},
		},
		{
			name:    "takes that there is no tracker",
			outcome: findings.Outcome{Group: "quality/names", NoTracker: true},
			want:    findings.Guard{Group: "quality/names", Title: "Title of names", NoTracker: true},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			report := twoGuards()

			err := report.Finish([]findings.Outcome{c.outcome})

			require.NoError(t, err)
			require.Equal(t, []findings.Guard{c.want, twoGuards().Guards[1]}, report.Guards,
				"expected the outcome on its guard")
		})
	}
}

func TestReport_Finish_refuses_a_guard_without_one_outcome(t *testing.T) {
	cases := []struct {
		name     string
		outcomes []findings.Outcome
	}{
		{name: "refuses none"},
		{name: "refuses an empty one", outcomes: []findings.Outcome{{Group: "quality/names"}}},
		{
			name:     "refuses two in one",
			outcomes: []findings.Outcome{{Group: "quality/names", Issue: "dk-1", InUse: "errcheck"}},
		},
		{
			name: "refuses two of one group",
			outcomes: []findings.Outcome{
				{Group: "quality/names", Issue: "dk-1"}, {Group: "quality/names", Issue: "dk-2"},
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			report := twoGuards()

			err := report.Finish(c.outcomes)

			require.ErrorContains(t, err, "quality/names", "expected the group named")
		})
	}
}

func TestGuard_Description_holds_what_the_issue_is_to_say(t *testing.T) {
	cases := []struct {
		name, example, want string
	}{
		{name: "ends with the estimate with no example"},
		{name: "ends with the example", example: "wrap it", want: "- example: wrap it\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			given := findings.Guard{
				Group: "quality/names", Title: "Title of names", Reviews: 3, Of: 4, Findings: 5,
				EstimateUSD: 30, Example: c.example,
			}

			got := given.Description()

			require.Equal(t, `Review findings group: quality/names

Title of names

- reviews with it: 3 of 4
- findings: 5
- a guard would save, estimate: $30.00
`+c.want, got, "expected the description")
		})
	}
}

func TestReport_Markdown_lists_the_proposed_guards(t *testing.T) {
	given := findings.Report{Guards: []findings.Guard{
		{Title: "A | one", Reviews: 3, Of: 4, EstimateUSD: 30, Issue: "dk-1"},
		{Title: "B", Reviews: 3, Of: 4, InUse: "errcheck"},
		{Title: "C", Reviews: 3, Of: 4, OtherProject: true},
		{Title: "D", Reviews: 3, Of: 4, NoTracker: true},
		{Title: "E", Reviews: 3, Of: 4},
	}}

	got := given.Markdown()

	require.Contains(t, got, `## Proposed guards

| Guard for | Reviews | Saves, estimate | Filed |
| --- | --- | --- | --- |
| A \| one | 3 of 4 | $30.00 | dk-1 |
| B | 3 of 4 | $0.00 | in use: errcheck |
| C | 3 of 4 | $0.00 | another project only |
| D | 3 of 4 | $0.00 | not filed: no tracker |
| E | 3 of 4 | $0.00 | not checked |

## Draft rubric (nothing uses it yet)
`, "expected the list")
}

func TestReport_Propose_marks_a_group_found_only_in_one_other_project(t *testing.T) {
	cases := []struct {
		name string
		keys []string
		want bool
	}{
		{name: "marks one other project's", keys: []string{"other", "other", "other"}, want: true},
		{name: "leaves this project's", keys: []string{here, here, here}},
		{name: "leaves one of two projects", keys: []string{"other", "another", "other"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			answers := answered([]sorting.Group{group("names")},
				found("a1", "names"), found("a2", "names"), found("a3", "names"))

			got := proposed(of(ours(), c.keys), answers)

			require.Len(t, got, 1, "expected the guard listed")
			require.Equal(t, c.want, got[0].OtherProject, "expected it marked")
		})
	}
}
