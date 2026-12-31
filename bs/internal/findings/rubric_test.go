package findings_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/findings"
	"github.com/gaqzi/bjornstack/bs/internal/review"
	"github.com/gaqzi/bjornstack/bs/internal/sorting"
)

// touching is a finding of the run's review in group, of a change to label.
func touching(run, words, label string) sorting.Finding {
	finding := found(run, words)
	finding.Touches = label

	return finding
}

// repeated is n of the finding.
func repeated(n int, finding sorting.Finding) []sorting.Finding {
	all := make([]sorting.Finding, n)
	for i := range all {
		all[i] = finding
	}

	return all
}

// opusGroup is a quality group that needs Opus.
func opusGroup() sorting.Group {
	deep := group("deep")
	deep.Sort = "opus"

	return deep
}

func TestBuild_drafts_a_row_of_the_rubric_per_reviewer_and_label(t *testing.T) {
	spec := run("s1", "x")
	spec.Reviewer = "spec"
	sonnet := group("names")
	sonnet.Sort = "sonnet"
	gap := sorting.Group{ID: "spec/gap", Title: "Title of gap", Sort: "tool"}
	answers := answered([]sorting.Group{sonnet, group("wraps"), opusGroup(), gap},
		touching("a1", "wraps", "skill text"),
		sorting.Finding{Run: "a1", Report: 1, Severity: "must", Story: true},
		touching("a1", "names", "skill text"),
		touching("a2", "names", "skill text"),
		touching("a2", "deep", "outside input"),
		sorting.Finding{Run: "s1", Report: 1, Group: "spec/gap", Severity: "must", Touches: "skill text"},
	)

	got := findings.Build(append(four(), spec), answers, time.UTC)

	require.Equal(t, []findings.RubricRow{
		{
			Reviewer: "quality", Touches: "outside input", Opus: 1, Verdict: "Opus",
			Groups: []findings.GroupCount{{ID: "quality/deep", Title: "Title of deep", Findings: 1}},
			IDs:    []string{"a2#2"},
		},
		{
			Reviewer: "quality", Touches: "skill text", Tool: 1, Sonnet: 2, Verdict: "too few to say",
			Groups: []findings.GroupCount{
				{ID: "quality/names", Title: "Title of names", Findings: 2},
				{ID: "quality/wraps", Title: "Title of wraps", Findings: 1},
			},
			IDs: []string{"a1#1", "a1#3", "a2#1"},
		},
		{
			Reviewer: "spec", Touches: "skill text", Tool: 1, Verdict: "too few to say",
			Groups: []findings.GroupCount{{ID: "spec/gap", Title: "Title of gap", Findings: 1}},
			IDs:    []string{"s1#1"},
		},
	}, got.Rubric, "expected the rows")
}

func TestBuild_says_which_model_a_row_of_the_rubric_needs(t *testing.T) {
	cases := []struct {
		name      string
		sonnet    int
		opus      int
		want      string
		wantCount int
	}{
		{name: "needs Opus with one opus finding among 10", sonnet: 9, opus: 1, want: "Opus"},
		{name: "needs Opus with one opus finding among few", opus: 1, want: "Opus"},
		{name: "needs Sonnet with 5 and none opus", sonnet: 5, want: "Sonnet"},
		{name: "cannot say with 4", sonnet: 4, want: "too few to say"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sonnet := group("names")
			sonnet.Sort = "sonnet"
			all := append(
				repeated(c.sonnet, touching("a1", "names", "skill text")),
				repeated(c.opus, touching("a1", "deep", "skill text"))...,
			)

			got := findings.Build(four(), answered([]sorting.Group{sonnet, opusGroup()}, all...), time.UTC)

			require.Len(t, got.Rubric, 1, "expected the row")
			require.Equal(t, c.want, got.Rubric[0].Verdict, "expected the verdict")
		})
	}
}

func TestBuild_leaves_the_findings_of_fix_rounds_out_of_the_rubric(t *testing.T) {
	runs := four()
	runs[0].Reports = append(runs[0].Reports, review.Report{Text: "Another must.", Kind: review.FixRound})
	later := touching("a1", "names", "skill text")
	later.Report = 2

	got := findings.Build(runs, answered([]sorting.Group{group("names")}, later), time.UTC)

	require.Empty(t, got.Rubric, "expected no row")
}

func TestBuild_makes_a_row_need_Opus_for_an_opus_finding_of_a_fix_round_alone(t *testing.T) {
	runs := four()
	runs[0].Reports = append(runs[0].Reports, review.Report{Text: "Another must.", Kind: review.FixRound})
	later := touching("a1", "deep", "skill text")
	later.Report = 2

	got := findings.Build(runs, answered([]sorting.Group{opusGroup()}, later), time.UTC)

	require.Equal(t, []findings.RubricRow{{
		Reviewer: "quality", Touches: "skill text", Verdict: "Opus", FixRoundOpus: []string{"a1#1"},
	}}, got.Rubric, "expected a row that counts nothing")
}

func TestReport_Compare_adds_the_rubric_of_the_last_report_to_this_one(t *testing.T) {
	last := before()
	last.Rubric = []findings.RubricRow{
		{
			Reviewer: "quality", Touches: "outside input", Sonnet: 1, Verdict: "too few to say",
			Groups: []findings.GroupCount{{ID: "quality/gone", Title: "Title of gone", Findings: 1}},
			IDs:    []string{"z1#1"},
		},
		{
			Reviewer: "quality", Touches: "skill text", Sonnet: 4, Verdict: "too few to say",
			Groups: []findings.GroupCount{{ID: "quality/names", Title: "Title of names", Findings: 4}},
			IDs:    []string{"z2#1", "z2#2", "z2#3", "z2#4"},
		},
		{Reviewer: "spec", Touches: "skill text", Verdict: "Opus", FixRoundOpus: []string{"z3#1"}},
	}
	sonnet := group("names")
	sonnet.Sort = "sonnet"
	runs, answers := four(), answered([]sorting.Group{sonnet}, touching("a1", "names", "skill text"))
	got := findings.Build(runs, answers, time.UTC)

	got.Compare(last, nil, runs, answers)

	require.Equal(t, []findings.RubricRow{
		last.Rubric[0],
		{
			Reviewer: "quality", Touches: "skill text", Sonnet: 5, Verdict: "Sonnet",
			Groups: []findings.GroupCount{{ID: "quality/names", Title: "Title of names", Findings: 5}},
			IDs:    []string{"z2#1", "z2#2", "z2#3", "z2#4", "a1#1"},
		},
		last.Rubric[2],
	}, got.Rubric, "expected the rows of both")
}

func TestReport_Markdown_shows_the_draft_rubric(t *testing.T) {
	given := findings.Report{Rubric: []findings.RubricRow{{
		Reviewer: "quality", Touches: "a | b", Tool: 1, Sonnet: 2, Opus: 3, Verdict: "Opus",
		Groups: []findings.GroupCount{{Title: "One.", Findings: 4}, {Title: "Two.", Findings: 2}},
		IDs:    []string{"a1#1"},
	}}}

	got := given.Markdown()

	require.Contains(t, got, `## Draft rubric (nothing uses it yet)

| Reviewer | Touches | Tool | Sonnet | Opus | Groups | Verdict |
| --- | --- | --- | --- | --- | --- | --- |
| quality | a \| b | 1 | 2 | 3 | One. (4); Two. (2) | Opus |

## Reviews by model
`, "expected the rubric")
}
