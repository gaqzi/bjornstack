package findings_test

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/findings"
	"github.com/gaqzi/bjornstack/bs/internal/review"
	"github.com/gaqzi/bjornstack/bs/internal/sorting"
)

// run is a quality run of a named project with a review that says text.
func run(id, text string) review.Run {
	return review.Run{
		ID: id, Reviewer: "quality", Project: "shop", Named: true, Model: "claude-opus-5-5", ProjectKey: "shop",
		Reports: []review.Report{{Time: time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC), Text: text, Kind: review.First}},
	}
}

// found is a finding of the run's review in group.
func found(run, group string) sorting.Finding {
	return sorting.Finding{Run: run, Report: 1, Group: "quality/" + group, Severity: "must"}
}

// group is a group of the quality reviewer.
func group(words string) sorting.Group {
	return sorting.Group{ID: "quality/" + words, Title: "Title of " + words, Sort: "tool"}
}

// answered is an answer with these groups and findings.
func answered(groups []sorting.Group, all ...sorting.Finding) []sorting.Answer {
	return []sorting.Answer{{Groups: groups, Findings: all}}
}

// four are four quality reviews.
func four() []review.Run {
	return []review.Run{run("a1", "x"), run("a2", "x"), run("a3", "x"), run("a4", "x")}
}

func TestBuild_counts_the_reviews_and_findings_of_each_group(t *testing.T) {
	third := found("a2", "names")
	third.File = "docs/a.md:12"
	first := found("a1", "names")
	first.File = "a.go"
	answers := answered([]sorting.Group{group("names")}, first, found("a1", "names"), third)

	got := findings.Build(four(), answers, time.UTC)

	require.Equal(t, []findings.Row{{
		ID: "quality/names", Reviewer: "quality", Title: "Title of names", Sort: "tool",
		Findings: 3, Reviews: 2, Of: 4, Percent: 50, FileTypes: []string{".go", ".md", "none"},
		ProjectKeys: []string{"shop"},
	}}, got.Groups, "expected the row")
}

func TestBuild_counts_the_findings_of_fix_rounds_apart(t *testing.T) {
	runs := four()
	runs[0].Reports = append(runs[0].Reports, review.Report{Text: "Another must.", Kind: review.FixRound})
	fixed := found("a1", "names")
	fixed.Report, fixed.File, fixed.Text = 2, "a.go", "Another must."

	got := findings.Build(runs, answered([]sorting.Group{group("names")}, fixed), time.UTC)

	require.Equal(t, []findings.Row{{
		ID: "quality/names", Reviewer: "quality", Title: "Title of names", Sort: "tool",
		Of: 4, FixRoundFindings: 1,
	}}, got.Groups, "expected it in no other column")
}

func TestBuild_counts_what_became_of_the_findings_of_reviews_and_fix_rounds(t *testing.T) {
	runs := four()
	runs[0].Reports = append(runs[0].Reports, review.Report{Text: "Another must.", Kind: review.FixRound})
	fated := func(report int, fate sorting.Fate) sorting.Finding {
		finding := found("a1", "names")
		finding.Report, finding.Fate = report, fate

		return finding
	}
	answers := answered([]sorting.Group{group("names")},
		fated(1, sorting.Fixed), fated(2, sorting.Fixed), fated(1, sorting.LetGo),
		fated(1, sorting.Unknown), fated(1, sorting.Unknown), fated(2, sorting.Unknown),
	)

	got := findings.Build(runs, answers, time.UTC)

	require.Equal(t, []findings.Row{{
		ID: "quality/names", Reviewer: "quality", Title: "Title of names", Sort: "tool",
		Findings: 4, Reviews: 1, Of: 4, Percent: 25, FixRoundFindings: 2, FileTypes: []string{"none"},
		Fixed: 2, LetGo: 1, Unknown: 3, ProjectKeys: []string{"shop"},
	}}, got.Groups, "expected each in the column of its fate")
}

func TestBuild_takes_the_example_from_the_words_of_a_named_projects_report(t *testing.T) {
	long := strings.Repeat("é", 201)
	cases := []struct {
		name, says, text, want string
		named                  bool
	}{
		{
			name: "shows the finding's words", says: "a.go:3: wrap\n  the error. must",
			text: "wrap the error.", named: true, want: "wrap the error.",
		},
		{name: "cuts it to 200 characters", says: long, text: long, named: true, want: strings.Repeat("é", 200)},
		{name: "shows nothing of another project", says: "wrap the error.", text: "wrap the error."},
		{name: "shows nothing the report does not say", says: "wrap the error.", text: "Secret.", named: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			given := run("a1", c.says)
			given.Named = c.named
			finding := found("a1", "names")
			finding.Text = c.text

			got := findings.Build([]review.Run{given}, answered([]sorting.Group{group("names")}, finding), time.UTC)

			require.Len(t, got.Groups, 1, "expected the row")
			require.Equal(t, c.want, got.Groups[0].Example, "expected the example")
		})
	}
}

func TestBuild_takes_a_file_type_only_from_what_looks_like_an_extension(t *testing.T) {
	cases := []struct {
		name, file, want string
		named            bool
	}{
		{name: "takes one of 8 letters and digits", file: "a.Markdow8:3-5", want: ".Markdow8", named: true},
		{name: "takes none of 9", file: "a.markdown9", want: "none", named: true},
		{name: "takes none from words after the file", file: "merger/load.go (AcmeTakeover.Price)", want: "none"},
		{name: "takes none from a name that starts with a dot", file: "conf/.env.acme", want: "none"},
		{name: "takes none from a dot alone", file: "notes.", want: "none"},
		{name: "shows a known extension of an unnamed project", file: "a.go:3", want: ".go"},
		{name: "shows it in small letters", file: "README.MD", want: ".md"},
		{name: "calls another of an unnamed project other", file: "deal.acme", want: "other"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			given := run("a1", "x")
			given.Named = c.named
			finding := found("a1", "names")
			finding.File = c.file

			got := findings.Build([]review.Run{given}, answered([]sorting.Group{group("names")}, finding), time.UTC)

			require.Len(t, got.Groups, 1, "expected the row")
			require.Equal(t, []string{c.want}, got.Groups[0].FileTypes, "expected the type")
		})
	}
}

func TestBuild_shows_an_example_of_the_security_reviewer_only_when_it_is_fixed(t *testing.T) {
	cases := []struct {
		name string
		fate sorting.Fate
		want string
	}{
		{name: "shows one that is fixed", fate: sorting.Fixed, want: "wrap it."},
		{name: "shows none that was let go", fate: sorting.LetGo},
		{name: "shows none of an unknown fate", fate: sorting.Unknown},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			given := run("a1", "wrap it.")
			given.Reviewer = "security"
			leak := sorting.Group{ID: "security/leak", Title: "Title of leak", Sort: "tool"}
			finding := sorting.Finding{
				Run: "a1", Report: 1, Group: leak.ID, Severity: "must", Fate: c.fate, Text: "wrap it.",
			}

			got := findings.Build([]review.Run{given}, answered([]sorting.Group{leak}, finding), time.UTC)

			require.Len(t, got.Groups, 1, "expected the row")
			require.Equal(t, c.want, got.Groups[0].Example, "expected the example")
		})
	}
}

// titles are the titles of the rows of got.
func titles(got findings.Report) []string {
	var all []string
	for _, row := range got.Groups {
		all = append(all, row.Title)
	}

	return all
}

func TestBuild_orders_the_rows_by_share_then_findings_then_title(t *testing.T) {
	spec := run("s1", "x")
	spec.Reviewer = "spec"
	wide := sorting.Group{ID: "spec/wide", Title: "Title of wide", Sort: "opus"}
	answers := answered(
		[]sorting.Group{group("b"), group("a"), group("more"), group("most"), wide},
		found("a1", "b"), found("a1", "a"), found("a1", "more"), found("a1", "more"),
		found("a1", "most"), found("a2", "most"), found("a3", "most"),
		sorting.Finding{Run: "s1", Report: 1, Group: "spec/wide", Severity: "must"},
	)

	got := findings.Build(append(four(), spec), answers, time.UTC)

	require.Equal(t,
		[]string{"Title of wide", "Title of most", "Title of more", "Title of a", "Title of b"},
		titles(got), "expected the order")
}

func TestBuild_rounds_the_share_to_a_whole_percent(t *testing.T) {
	cases := []struct {
		name     string
		of, with int
		want     int
	}{
		{name: "rounds 33.3 down", of: 3, with: 1, want: 33},
		{name: "rounds 66.7 up", of: 3, with: 2, want: 67},
		{name: "rounds a half up", of: 8, with: 1, want: 13},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			runs := append(four(), four()...)[:c.of]

			got := findings.Build(numbered(runs), answered([]sorting.Group{group("names")}, inRuns(c.with)...), time.UTC)

			require.Len(t, got.Groups, 1, "expected the row")
			require.Equal(t, c.want, got.Groups[0].Percent, "expected the share")
		})
	}
}

// numbered gives runs the ids r0, r1 and so on.
func numbered(runs []review.Run) []review.Run {
	for i := range runs {
		runs[i].ID = "r" + strconv.Itoa(i)
	}

	return runs
}

// inRuns is a finding in each of the first n numbered runs.
func inRuns(n int) []sorting.Finding {
	all := make([]sorting.Finding, 0, n)
	for i := range n {
		all = append(all, found("r"+strconv.Itoa(i), "names"))
	}

	return all
}

func TestBuild_keeps_the_title_a_group_was_first_given(t *testing.T) {
	later := group("names")
	later.Title = "Another title"
	answers := []sorting.Answer{
		{Groups: []sorting.Group{group("names")}, Findings: []sorting.Finding{found("a1", "names")}},
		{Groups: []sorting.Group{later}, Findings: []sorting.Finding{found("a2", "names")}},
	}

	got := findings.Build(four(), answers, time.UTC)

	require.Equal(t, []string{"Title of names"}, titles(got), "expected one row")
}

func TestBuild_counts_what_no_row_holds(t *testing.T) {
	runs := four()
	runs[1].Model = "claude-sonnet-5-6"
	runs[0].Reports[0].Time = time.Date(2026, 2, 27, 23, 30, 0, 0, time.UTC)
	runs[0].Reports = append(runs[0].Reports, review.Report{
		Time: time.Date(2026, 3, 4, 9, 0, 0, 0, time.UTC), Kind: review.FixRound,
	})
	story := sorting.Finding{Run: "a1", Report: 1, Severity: "must", Story: true}
	later := story
	later.Report = 2

	got := findings.Build(runs, answered(nil, story, later), time.FixedZone("east", 3600))

	require.Equal(t, findings.Report{
		Oldest: "2026-02-28", Newest: "2026-03-04", StoryFindings: 1, FixRoundStoryFindings: 1,
		Groups: []findings.Row{}, Rubric: []findings.RubricRow{},
		Models: []findings.Model{{Name: "claude-opus-5-5", Reviews: 3}, {Name: "claude-sonnet-5-6", Reviews: 1}},
	}, got, "expected the dates, the story findings and the models")
}
