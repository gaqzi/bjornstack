package retro_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/testsetup"
)

// used is a run of a reviewer in the folder cwd that read input tokens of
// sonnet, $2.00 a million.
func used(t *testing.T, projects *testsetup.Projects, agent testsetup.Subagent, cwd string, input int) {
	t.Helper()
	projects.Meta(agent, "bjornstack:reviewer-spec", "Spec review dk-1")
	projects.Transcript(agent, testsetup.Line{
		Type: "assistant", Timestamp: "2026-03-01T09:05:00Z", Cwd: cwd, Entrypoint: "cli", Model: "claude-sonnet-5-6",
		Content: testsetup.TextBlocks("One must: wrap it."), ID: "m-" + agent.ID,
		Usage: map[string]any{"input_tokens": input},
	}.JSON(t))
}

// usedInEach is a run in each of the sessions, in cwd, that read nothing.
func usedInEach(t *testing.T, projects *testsetup.Projects, cwd string, ids ...string) {
	t.Helper()
	for _, id := range ids {
		used(t, projects, testsetup.Subagent{Folder: "-work-secret", Session: id, ID: id}, cwd, 0)
	}
}

// threeReviews is bs-review-retro after it collected in root three reviews of
// it, which used $4.00, $1.00 and nothing, and a sorter put a finding of each
// in spec/unwrapped and another of the first in spec/other.
func threeReviews(t *testing.T, root string) (step func(args ...string) (string, error)) {
	t.Helper()
	projects := testsetup.NewProjects(t)
	for i, input := range []int{2_000_000, 500_000, 0} {
		id := []string{"a1", "a2", "a3"}[i]
		used(t, projects, testsetup.Subagent{Folder: "-work-shop", Session: "s" + id, ID: id}, root, input)
	}
	step = stepper(t, root, projects.Dir())
	_, err := step("collect")
	require.NoError(t, err, "setup: collect")
	printed, err := step("next")
	require.NoError(t, err, "setup: ask for the next batch")
	testsetup.WriteFile(t, said(t, printed, "answer"), `{
		"groups": [{"id": "spec/unwrapped", "title": "An error is not wrapped.", "sort": "tool"},
			{"id": "spec/other", "title": "Another.", "sort": "sonnet"}],
		"findings": [`+finding("a1", "spec/unwrapped")+`, `+finding("a1", "spec/other")+`,
			`+finding("a2", "spec/unwrapped")+`, `+finding("a3", "spec/unwrapped")+`]
	}`)

	return step
}

// finding is a finding of the run in group, as a sorter answers it.
func finding(run, group string) string {
	return `{"run": "` + run + `", "report": 1, "group": "` + group + `", "file": "a.go", "severity": "must",
		"fate": "unknown", "touches": "outside input", "text": "One must:"}`
}

// lastReport is a report's data that holds the group spec/unwrapped.
const lastReport = `{"name": "2026-02-01", "groups": [` +
	`{"id": "spec/unwrapped", "title": "The title of before.", "sort": "tool"}]}`

// withReport is a repository with a report committed that holds data.
func withReport(t *testing.T, data string) *testsetup.Repo {
	t.Helper()
	repo := project(t)
	repo.Write("docs/review-findings/2026-02-01.json", data)
	repo.Commit()

	return repo
}

func TestCommand_Run_gives_the_sorter_the_groups_of_the_last_report_first(t *testing.T) {
	root := withReport(t, lastReport).Path(".")
	step := collected(t, root, 40_000)
	first := sortNext(t, step, "a1", "Another title")
	require.JSONEq(t,
		`{"groups": [{"id": "spec/unwrapped", "title": "The title of before.", "sort": "tool"}]}`,
		written(t, root, "groups.json"), "expected those of the last report before any is sorted")

	_, err := step("next")

	require.NoError(t, err)
	require.Contains(t, first, "batches to sort: 2 of 2\n", "setup: nothing sorted before")
	require.JSONEq(t,
		`{"groups": [{"id": "spec/unwrapped", "title": "The title of before.", "sort": "tool"}],
			"touches": ["outside input"]}`,
		written(t, root, "groups.json"), "expected the group as the last report had it")
}

func TestCommand_Run_reports_a_group_as_the_last_report_had_it(t *testing.T) {
	root := withReport(t, lastReport).Path(".")
	step := threeReviews(t, root)

	printed, err := step("report")

	require.NoError(t, err)
	markdown := read(t, filepath.Join(said(t, printed, "worktree"), "docs", "review-findings", "2026-03-01.md"))
	require.Contains(t, markdown, "| The title of before. | spec | tool |", "expected the title of before")
	require.NotContains(t, markdown, "An error is not wrapped.", "expected not the sorter's")
}

func TestCommand_Run_names_a_last_report_it_cannot_read(t *testing.T) {
	cases := []struct {
		name, verb string
	}{
		{name: "does for next", verb: "next"},
		{name: "does for report", verb: "report"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := withReport(t, "{").Path(".")
			step := collected(t, root, 0)
			printed := answerAll(t, root)

			_, err := step(c.verb)

			require.ErrorContains(t, err, "docs/review-findings/2026-02-01.json", "expected the file named "+printed)
		})
	}
}

// answerAll answers the one batch of the runs a1 and a2 in root, which next
// cannot name when the last report cannot be read, and returns its file.
func answerAll(t *testing.T, root string) string {
	t.Helper()
	whole := project(t).Path(".")
	step := collected(t, whole, 0)
	printed, err := step("next")
	require.NoError(t, err, "setup: ask for the next batch")
	file := filepath.Join(root, "tmp", "review-retro", "answers", filepath.Base(said(t, printed, "answer")))
	testsetup.WriteFile(t, file, `{"no_findings": ["a1", "a2"]}`)

	return file
}

func TestCommand_Run_proposes_a_guard_and_says_what_to_file(t *testing.T) {
	root := project(t).Path(".")
	step := threeReviews(t, root)
	folder := filepath.Join(root, "tmp", "review-retro")
	testsetup.WriteFile(t, filepath.Join(folder, "guards.json"), `{"guards": []}`)

	printed, err := step("report")

	require.NoError(t, err)
	require.Contains(t, printed, "guards to file: 1\nto file: "+filepath.Join(folder, "to-file.json")+
		"\noutcomes: "+filepath.Join(folder, "guards.json")+"\n", "expected what to do next")
	description := filepath.Join(folder, "guard-001.md")
	require.JSONEq(t, `{"guards": [{"group": "spec/unwrapped", "title": "An error is not wrapped.",
		"description_file": "`+description+`"}]}`, written(t, root, "to-file.json"), "expected the guard to file")
	require.Equal(t, `Review findings group: spec/unwrapped

An error is not wrapped.

- reviews with it: 3 of 3
- findings: 3
- a guard would save, estimate: $3.00
- example: One must:
`, read(t, description), "expected what the issue is to say")
	require.NoFileExists(t, filepath.Join(folder, "guards.json"), "expected the outcomes of before gone")
}

func TestCommand_Run_files_nothing_for_a_guard_only_another_project_has(t *testing.T) {
	root := project(t).Path(".")
	projects := testsetup.NewProjects(t)
	usedInEach(t, projects, "/work/secret", "a1", "a2", "a3")
	step := stepper(t, root, projects.Dir())
	_, err := step("collect")
	require.NoError(t, err, "setup: collect")
	next, err := step("next")
	require.NoError(t, err, "setup: ask for the next batch")
	testsetup.WriteFile(t, said(t, next, "answer"), `{
		"groups": [{"id": "spec/unwrapped", "title": "An error is not wrapped.", "sort": "tool"}],
		"findings": [`+finding("a1", "spec/unwrapped")+`, `+finding("a2", "spec/unwrapped")+`,
			`+finding("a3", "spec/unwrapped")+`]
	}`)

	printed, err := step("report")

	require.NoError(t, err)
	require.Contains(t, printed, "guards to file: 0\n", "expected nothing to file")
	markdown := read(t, filepath.Join(said(t, printed, "worktree"), "docs", "review-findings", "2026-03-01.md"))
	require.Contains(t, markdown, "| An error is not wrapped. | 3 of 3 | $0.00 | another project only |",
		"expected it listed")
}

func TestCommand_Run_files_the_next_guard_after_one_of_another_project(t *testing.T) {
	root := project(t).Path(".")
	projects := testsetup.NewProjects(t)
	// What the other project's runs used puts its guard first.
	used(t, projects, testsetup.Subagent{Folder: "-work-secret", Session: "a1", ID: "a1"}, "/work/secret", 1_000_000)
	usedInEach(t, projects, "/work/secret", "a2", "a3")
	usedInEach(t, projects, root, "b1", "b2", "b3")
	step := stepper(t, root, projects.Dir())
	_, err := step("collect")
	require.NoError(t, err, "setup: collect")
	next, err := step("next")
	require.NoError(t, err, "setup: ask for the next batch")
	testsetup.WriteFile(t, said(t, next, "answer"), `{
		"groups": [{"id": "spec/theirs", "title": "Theirs.", "sort": "tool"},
			{"id": "spec/ours", "title": "Ours.", "sort": "tool"}],
		"findings": [`+finding("a1", "spec/theirs")+`, `+finding("a2", "spec/theirs")+`,
			`+finding("a3", "spec/theirs")+`, `+finding("b1", "spec/ours")+`, `+finding("b2", "spec/ours")+`,
			`+finding("b3", "spec/ours")+`]
	}`)

	printed, err := step("report")

	require.NoError(t, err)
	require.Contains(t, printed, "guards to file: 1\n", "expected the one of this project")
	require.Contains(t, written(t, root, "to-file.json"), `"group": "spec/ours"`, "expected it")
}

func TestCommand_Run_adds_what_came_of_the_guards_to_the_report(t *testing.T) {
	root := project(t).Path(".")
	step := threeReviews(t, root)
	reported, err := step("report")
	require.NoError(t, err, "setup: report")
	testsetup.WriteFile(t, said(t, reported, "outcomes"),
		`{"guards": [{"group": "spec/unwrapped", "issue": "dk-7"}]}`)

	printed, err := step("report", "--finish", "2026-03-01")

	require.NoError(t, err)
	worktree := said(t, reported, "worktree")
	require.Equal(t, "report: 2026-03-01\nworktree: "+worktree+"\n", printed, "expected the same report")
	folder := filepath.Join(worktree, "docs", "review-findings")
	assertHolds(t, read(t, filepath.Join(folder, "2026-03-01.md")), []string{
		"# Review findings 2026-03-01", "| An error is not wrapped. | 3 of 3 | $3.00 | dk-7 |", "- reviews: 3",
	})
	assertHolds(t, read(t, filepath.Join(folder, "2026-03-01.json")), []string{`"issue": "dk-7"`, `"percent": 100`})
	require.NoFileExists(t, filepath.Join(folder, "2026-03-01-2.md"), "expected no new name")
}

func TestCommand_Run_does_not_finish_a_report_without_an_outcome_of_each_guard(t *testing.T) {
	cases := []struct {
		name, outcomes, says string
	}{
		{name: "says that there are none to read", says: "guards.json"},
		{name: "says that they are not JSON", outcomes: "{", says: "guards.json"},
		{name: "names the guard with none", outcomes: `{"guards": []}`, says: "spec/unwrapped"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := project(t).Path(".")
			step := threeReviews(t, root)
			reported, err := step("report")
			require.NoError(t, err, "setup: report")
			writeIf(t, said(t, reported, "outcomes"), c.outcomes)

			_, err = step("report", "--finish", "2026-03-01")

			require.ErrorContains(t, err, c.says, "expected to be told")
		})
	}
}

// writeIf writes text to file, if there is any.
func writeIf(t *testing.T, file, text string) {
	t.Helper()
	if text != "" {
		testsetup.WriteFile(t, file, text)
	}
}

func TestCommand_Run_finishes_only_a_report_that_is_there(t *testing.T) {
	cases := []struct {
		name, report, says string
	}{
		{name: "refuses what is no report's name", report: "../../x", says: "usage"},
		{name: "says that the report is not there", report: "2026-03-01", says: "2026-03-01.json"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			step := stepper(t, project(t).Path("."), t.TempDir())

			_, err := step("report", "--finish", c.report)

			require.ErrorContains(t, err, c.says, "expected to be told")
		})
	}
}
