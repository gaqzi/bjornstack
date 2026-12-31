package sorting_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/review"
	"github.com/gaqzi/bjornstack/bs/internal/sorting"
)

// batch is a batch of a spec run a1 and a quality run a2.
func batch() sorting.Batch {
	report := []sorting.Report{{Number: 1, Kind: review.First, Text: "One must."}}

	return sorting.Batch{Runs: []sorting.Run{
		{ID: "a1", Reviewer: "spec", Reports: report},
		{ID: "a2", Reviewer: "quality", Reports: report},
	}}
}

const (
	goodGroup   = `{"id": "spec/untested-limit", "title": "A limit has no test", "sort": "sonnet"}`
	goodFinding = `{"run": "a1", "report": 1, "group": "spec/untested-limit", "file": "a.go",
		"severity": "must", "rule": "", "story": false, "fate": "let go", "touches": "outside input", "text": "One must."}`
	untouched = `{"run": "a1", "report": 1, "group": "spec/untested-limit", "severity": "must", "fate": "fixed"`
)

// answer is a sorter's answer with these groups and findings, and no finding
// for a2.
func answer(groups, findings string) []byte {
	return []byte(`{"groups": [` + groups + `], "findings": [` + findings + `], "no_findings": ["a2"]}`)
}

func TestBatch_Read_takes_an_answer_that_sorts_every_run(t *testing.T) {
	got, err := batch().Read(answer(goodGroup, goodFinding))

	require.NoError(t, err)
	require.Equal(t, sorting.Answer{
		Groups: []sorting.Group{{ID: "spec/untested-limit", Title: "A limit has no test", Sort: "sonnet"}},
		Findings: []sorting.Finding{{
			Run: "a1", Report: 1, Group: "spec/untested-limit", File: "a.go", Severity: "must", Fate: sorting.LetGo,
			Touches: "outside input", Text: "One must.",
		}},
		NoFindings: []string{"a2"},
	}, got, "expected the answer")
}

func TestBatch_Read_takes_a_group_sorted_opus(t *testing.T) {
	deep := `{"id": "spec/untested-limit", "title": "A limit has no test", "sort": "opus"}`

	got, err := batch().Read(answer(deep, goodFinding))

	require.NoError(t, err)
	require.Equal(t,
		[]sorting.Group{{ID: "spec/untested-limit", Title: "A limit has no test", Sort: "opus"}},
		got.Groups, "expected the group")
}

func TestBatch_Read_takes_a_story_finding_with_no_group(t *testing.T) {
	story := `{"run": "a1", "report": 1, "severity": "should", "story": true, "fate": "fixed"}`

	got, err := batch().Read(answer("", story))

	require.NoError(t, err)
	require.Equal(t,
		[]sorting.Finding{{Run: "a1", Report: 1, Severity: "should", Story: true, Fate: sorting.Fixed}},
		got.Findings, "expected the finding")
}

func TestBatch_Read_refuses_an_answer_that_does_not_sort_the_batch(t *testing.T) {
	cases := []struct {
		name, groups, findings, why string
	}{
		{name: "one that leaves out a run", why: "leaves out run a1"},
		{
			name: "a group it lists others than", findings: goodFinding, why: "the answer does not list",
			groups: `{"id": "spec/another", "title": "Another", "sort": "tool"}`,
		},
		{
			name: "a title with a backtick", findings: goodFinding, why: "holds a backtick or a /",
			groups: "{\"id\": \"spec/untested-limit\", \"title\": \"A `limit`\", \"sort\": \"tool\"}",
		},
		{
			name: "a title with a slash", findings: goodFinding, why: "holds a backtick or a /",
			groups: `{"id": "spec/untested-limit", "title": "A and/or limit", "sort": "tool"}`,
		},
		{
			name: "a group with no title", findings: goodFinding, why: "has no title",
			groups: `{"id": "spec/untested-limit", "sort": "tool"}`,
		},
		{
			name: "a sort there is not", findings: goodFinding, why: "tool, sonnet or opus",
			groups: `{"id": "spec/untested-limit", "title": "A limit", "sort": "haiku"}`,
		},
		{
			name: "an id of another shape", findings: goodFinding, why: "is not <reviewer>/<words-with-dashes>",
			groups: `{"id": "spec/Untested limit", "title": "A limit", "sort": "tool"}`,
		},
		{name: "a group it does not list", findings: goodFinding, why: "names a group the answer does not list"},
		{
			name: "a group of another reviewer", why: "in a group of another reviewer",
			groups:   `{"id": "quality/untested-limit", "title": "A limit", "sort": "tool"}`,
			findings: `{"run": "a1", "report": 1, "group": "quality/untested-limit", "severity": "must", "fate": "fixed"}`,
		},
		{
			name: "a finding with no label of what it touches", groups: goodGroup, why: "says nothing it touches",
			findings: untouched + `}`,
		},
		{
			name: "a label with a slash", groups: goodGroup, why: "holds a backtick or a /",
			findings: untouched + `, "touches": "work/shop"}`,
		},
		{
			name: "a label with a backtick", groups: goodGroup, why: "holds a backtick or a /",
			findings: untouched + ", \"touches\": \"`load`\"}",
		},
		{
			name: "a severity there is not", groups: goodGroup, why: "must or should",
			findings: `{"run": "a1", "report": 1, "group": "spec/untested-limit", "severity": "nit"}`,
		},
		{
			name: "a fate there is not", groups: goodGroup, why: "fixed, let go or unknown",
			findings: `{"run": "a1", "report": 1, "group": "spec/untested-limit", "severity": "must"}`,
		},
		{
			name: "a report the run does not have", groups: goodGroup, why: "has no report 2",
			findings: `{"run": "a1", "report": 2, "group": "spec/untested-limit", "severity": "must"}`,
		},
		{
			name: "a report numbered zero", groups: goodGroup, why: "has no report 0",
			findings: `{"run": "a1", "group": "spec/untested-limit", "severity": "must"}`,
		},
		{
			name: "a run it was not given", groups: goodGroup, why: "is not in the batch",
			findings: goodFinding + `, {"run": "a9", "report": 1, "story": true, "severity": "must"}`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := batch().Read(answer(c.groups, c.findings))

			require.ErrorContains(t, err, c.why, "expected the answer to be refused")
		})
	}
}

func TestBatch_Read_names_every_fault_with_its_finding_and_the_bad_value(t *testing.T) {
	groups := `{"id": "spec/untested-limit", "title": "A/limit", "sort": "haiku"}, {"id": "spec/Bad", "sort": "tool"}`
	findings := goodFinding + `,
		{"run": "a1", "report": 1, "group": "spec/nosuch", "severity": "nit", "fate": "gone", "touches": "a/b"},
		{"run": "a9"}`

	_, err := batch().Read([]byte(`{"groups": [` + groups + `], "findings": [` + findings + `]}`))

	require.ErrorContains(t, err, `the title of group "spec/untested-limit" holds a backtick or a /: "A/limit"
the sort of group "spec/untested-limit" is not tool, sonnet or opus: "haiku"
group id "spec/Bad" is not <reviewer>/<words-with-dashes>
group "spec/Bad" has no title
finding 2, of run "a1": the severity is not must or should: "nit"
finding 2, of run "a1": the fate is not fixed, let go or unknown: "gone"
finding 2, of run "a1": it names a group the answer does not list: "spec/nosuch"
finding 2, of run "a1": what it touches holds a backtick or a /: "a/b"
finding 3, of run "a9": the run is not in the batch
the answer leaves out run a2`, "expected every fault")
}

func TestBatch_Read_refuses_an_answer_that_was_cut_off(t *testing.T) {
	_, err := batch().Read([]byte(`{"groups": [`))

	require.ErrorContains(t, err, "is not an answer", "expected it to be refused")
}
