package retro_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/testsetup"
)

// project is a repository with a commit on main.
func project(t *testing.T) *testsetup.Repo {
	t.Helper()
	repo := testsetup.NewRepo(t)
	repo.Write("README", "")
	repo.Commit()
	repo.Git("branch", "--move", "--force", "main")

	return repo
}

// collected is bs-review-retro after it collected, in root, a spec review of
// the root and one of another project, each in a session of its own and each
// long enough for a batch of its own when long.
func collected(t *testing.T, root string, long int) (step func(args ...string) (string, error)) {
	t.Helper()
	projects := testsetup.NewProjects(t)
	ran(t, projects, shopRun, root, "One must: wrap it. "+strings.Repeat("x", long))
	ran(t, projects, secretRun, "/work/secret", "One must: the SECRET key. "+strings.Repeat("y", long))
	step = stepper(t, root, projects.Dir())
	_, err := step("collect")
	require.NoError(t, err, "setup: collect")

	return step
}

// stepper runs a command of bs-review-retro in root and returns what it
// printed.
func stepper(t *testing.T, root, projects string) func(args ...string) (string, error) {
	t.Helper()

	return func(args ...string) (string, error) {
		cmd, stdout, _ := command(projects)
		err := cmd.Run(t.Context(), root, args)

		return stdout.String(), err
	}
}

// said is what follows name on its line of printed.
func said(t *testing.T, printed, name string) string {
	t.Helper()
	_, after, found := strings.Cut(printed, name+": ")
	require.True(t, found, "expected %s in %q", name, printed)
	value, _, _ := strings.Cut(after, "\n")

	return value
}

// sortNext answers the batch next names with a finding in group for the run,
// and returns what next printed.
func sortNext(t *testing.T, step func(args ...string) (string, error), run, title string) string {
	t.Helper()
	printed, err := step("next")
	require.NoError(t, err, "setup: ask for the next batch")
	answer(t, said(t, printed, "answer"), run, title)

	return printed
}

// answer writes the answer of a sorter that found one thing in run.
func answer(t *testing.T, path, run, title string) {
	t.Helper()
	testsetup.WriteFile(t, path, `{
		"groups": [{"id": "spec/unwrapped", "title": "`+title+`", "sort": "tool"}],
		"findings": [{"run": "`+run+`", "report": 1, "group": "spec/unwrapped", "file": "a.go", "severity": "must",
			"fate": "fixed", "touches": "outside input", "text": "One must:"}],
		"no_findings": []
	}`)
}

func TestCommand_Run_gives_the_sorter_each_label_made_so_far_once(t *testing.T) {
	root := project(t).Path(".")
	step := collected(t, root, 40_000)
	printed, err := step("next")
	require.NoError(t, err, "setup: ask for the next batch")
	found := func(label string) string {
		return `{"run": "a1", "report": 1, "group": "spec/unwrapped", "severity": "must", "fate": "fixed", ` +
			`"touches": "` + label + `"}`
	}
	testsetup.WriteFile(t, said(t, printed, "answer"), `{
		"groups": [{"id": "spec/unwrapped", "title": "An error", "sort": "tool"}],
		"findings": [`+found("skill text")+`, `+found("outside input")+`, `+found("skill text")+`]
	}`)

	_, err = step("next")

	require.NoError(t, err)
	require.JSONEq(t, `{"groups": [{"id": "spec/unwrapped", "title": "An error", "sort": "tool"}],
		"touches": ["skill text", "outside input"]}`, written(t, root, "groups.json"), "expected each label once")
}

func TestCommand_Run_writes_the_batches_and_clears_those_of_before(t *testing.T) {
	root := project(t).Path(".")
	step := collected(t, root, 40_000)
	require.FileExists(t, filepath.Join(root, "tmp", "review-retro", "batch-002.json"), "setup: two batches")
	projects := testsetup.NewProjects(t)
	ran(t, projects, shopRun, root, "NO_FINDINGS")

	_, err := step("collect", "--projects", projects.Dir())

	require.NoError(t, err)
	require.JSONEq(t, `{"runs": [{"id": "a1", "reviewer": "spec", "session": "s1",
		"reports": [{"number": 1, "kind": "review", "text": "NO_FINDINGS"}]}]}`,
		written(t, root, "batch-001.json"), "expected the batch of the new runs")
	require.NoFileExists(t, filepath.Join(root, "tmp", "review-retro", "batch-002.json"), "expected the old one gone")
}

func TestCommand_Run_names_next_only_a_batch_that_has_no_answer(t *testing.T) {
	root := project(t).Path(".")
	step := collected(t, root, 40_000)

	first := sortNext(t, step, "a1", "An error is not wrapped")

	require.Contains(t, first, "batches to sort: 2 of 2\n", "expected both to be left")
	require.Equal(t, filepath.Join(root, "tmp", "review-retro", "batch-001.json"), said(t, first, "batch"))
	second, err := step("next")
	require.NoError(t, err)
	require.Contains(t, second, "batches to sort: 1 of 2\n", "expected one to be left")
	require.Equal(t, filepath.Join(root, "tmp", "review-retro", "batch-002.json"), said(t, second, "batch"))
	require.JSONEq(t,
		`{"groups": [{"id": "spec/unwrapped", "title": "An error is not wrapped", "sort": "tool"}],
			"touches": ["outside input"]}`,
		written(t, root, "groups.json"), "expected the groups made so far")
	answer(t, said(t, second, "answer"), "a2", "Another title")
	last, err := step("next")
	require.NoError(t, err)
	require.Equal(t, "nothing left to sort\n", last, "expected all sorted")
}

// ranLong is a spec review of root in a session of its own for each of ids,
// each long enough for a batch of its own.
func ranLong(t *testing.T, projects *testsetup.Projects, root string, ids ...string) {
	t.Helper()
	for _, id := range ids {
		ran(t, projects, testsetup.Subagent{Folder: "-work-shop", Session: "s" + id, ID: id}, root,
			"One must: wrap it. "+strings.Repeat("x", 40_000))
	}
}

func TestCommand_Run_sorts_only_the_batch_left_when_it_is_started_again(t *testing.T) {
	root := project(t).Path(".")
	projects := testsetup.NewProjects(t)
	ranLong(t, projects, root, "a1", "a2", "a3")
	step := stepper(t, root, projects.Dir())
	_, err := step("collect")
	require.NoError(t, err, "setup: collect")
	sortNext(t, step, "a1", "An error is not wrapped")
	sortNext(t, step, "a2", "An error is not wrapped")
	_, err = step("collect")
	require.NoError(t, err, "setup: collect again")

	printed, err := step("next")

	require.NoError(t, err)
	require.Contains(t, printed, "batches to sort: 1 of 3\n", "expected the answered ones kept")
}

func TestCommand_Run_gives_the_next_sorter_every_group_of_an_answer(t *testing.T) {
	root := project(t).Path(".")
	step := collected(t, root, 40_000)
	printed, err := step("next")
	require.NoError(t, err, "setup: ask for the next batch")
	groups := `[{"id": "spec/unwrapped", "title": "An error", "sort": "tool"},
		{"id": "spec/other", "title": "Another", "sort": "sonnet"}]`
	testsetup.WriteFile(t, said(t, printed, "answer"),
		`{"groups": `+groups+`, "findings": [], "no_findings": ["a1"]}`)

	_, err = step("next")

	require.NoError(t, err)
	require.JSONEq(t, `{"groups": `+groups+`}`, written(t, root, "groups.json"), "expected both")
}

func TestCommand_Run_reports_how_many_fix_rounds_and_headless_runs_there_were(t *testing.T) {
	root := project(t).Path(".")
	projects := testsetup.NewProjects(t)
	line := func(entrypoint, kind, content string) string {
		return testsetup.Line{
			Type: kind, Timestamp: "2026-03-01T09:05:00Z", Cwd: root, Entrypoint: entrypoint, Content: content,
		}.JSON(t)
	}
	projects.Meta(shopRun, "bjornstack:reviewer-spec", "Spec review dk-1")
	projects.Transcript(shopRun,
		line("cli", "assistant", "One must."),
		line("cli", "user", "The coordinator sent a message while you were working:\nCheck the fix."),
		line("cli", "assistant", "NO_FINDINGS"),
	)
	projects.Meta(secretRun, "bjornstack:reviewer-spec", "Spec review dk-1")
	projects.Transcript(secretRun, line("sdk-cli", "assistant", "NO_FINDINGS"))
	step := stepper(t, root, projects.Dir())
	_, err := step("collect")
	require.NoError(t, err, "setup: collect")
	next, err := step("next")
	require.NoError(t, err, "setup: ask for the next batch")
	testsetup.WriteFile(t, said(t, next, "answer"), `{"groups": [], "findings": [], "no_findings": ["a1"]}`)

	printed, err := step("report")

	require.NoError(t, err)
	assertHolds(t, read(t, filepath.Join(said(t, printed, "worktree"), "docs", "review-findings", "2026-03-01.json")),
		[]string{`"fix_rounds": 1,`, `"headless": 1,`})
}

func TestCommand_Run_fails_to_report_in_a_repository_with_no_main(t *testing.T) {
	repo := project(t)
	repo.Git("branch", "--move", "trunk")
	step := collected(t, repo.Path("."), 0)
	answerBoth(t, step)

	printed, err := step("report")

	require.ErrorContains(t, err, "make the place of the report", "expected to be told")
	require.ErrorContains(t, err, "main", "expected the branch named")
	require.Empty(t, printed, "expected nothing printed")
}

func TestCommand_Run_names_a_batch_again_whose_answer_does_not_sort_it(t *testing.T) {
	root := project(t).Path(".")
	step := collected(t, root, 0)
	first := sortNext(t, step, "a1", "An error is not wrapped")

	again, err := step("next")

	require.NoError(t, err)
	require.Equal(t, said(t, first, "batch"), said(t, again, "batch"), "expected the same batch")
	require.Equal(t, "the answer leaves out run a2", said(t, again, "not taken"), "expected why")
}

func TestCommand_Run_says_on_one_line_all_that_is_wrong_with_an_answer(t *testing.T) {
	root := project(t).Path(".")
	step := collected(t, root, 0)
	printed, err := step("next")
	require.NoError(t, err, "setup: ask for the next batch")
	testsetup.WriteFile(t, said(t, printed, "answer"), `{}`)

	again, err := step("next")

	require.NoError(t, err)
	require.Equal(t, "the answer leaves out run a1; the answer leaves out run a2", said(t, again, "not taken"),
		"expected both")
}

func TestCommand_Run_refuses_an_answer_that_names_a_project_that_is_not_named(t *testing.T) {
	step := collected(t, project(t).Path("."), 0)
	printed, err := step("next")
	require.NoError(t, err, "setup: ask for the next batch")
	answer(t, said(t, printed, "answer"), "a1", "The secret is logged")

	again, err := step("next")

	require.NoError(t, err)
	require.Contains(t, said(t, again, "not taken"), `holds "secret"`, "expected why")
}

func TestCommand_Run_says_on_one_line_why_a_batch_was_not_sorted(t *testing.T) {
	step := collected(t, project(t).Path("."), 0)
	printed, err := step("next")
	require.NoError(t, err, "setup: ask for the next batch")
	testsetup.WriteFile(t, said(t, printed, "answer"), `{}`)

	_, err = step("report")

	require.ErrorContains(t, err, "batch-001.json: the answer leaves out run a1; the answer leaves out run a2",
		"expected both on the batch's line")
}

func TestCommand_Run_commits_nothing_but_writes_the_report_in_a_worktree(t *testing.T) {
	repo := project(t)
	root := repo.Path(".")
	step := collected(t, root, 40_000)
	sortNext(t, step, "a1", "An error is not wrapped")
	sortNext(t, step, "a2", "Another title")

	printed, err := step("report")

	require.NoError(t, err)
	worktree := filepath.Join(root, ".claude", "worktrees", "review-findings-2026-03-01")
	folder := filepath.Join(root, "tmp", "review-retro")
	require.Equal(t,
		"report: 2026-03-01\nbranch: review-findings-2026-03-01\nworktree: "+worktree+"\nguards to file: 0\n"+
			"to file: "+filepath.Join(folder, "to-file.json")+"\noutcomes: "+filepath.Join(folder, "guards.json")+"\n",
		printed, "expected where it went")
	markdown := read(t, filepath.Join(worktree, "docs", "review-findings", "2026-03-01.md"))
	assertHolds(t, markdown, []string{
		"# Review findings 2026-03-01", "- reviews: 2",
		"| An error is not wrapped | spec | tool | 2 | 2 of 2, 100% | 0 | 2 | 0 | 0 | .go | One must: |",
	})
	data := read(t, filepath.Join(worktree, "docs", "review-findings", "2026-03-01.json"))
	assertHolds(t, data, []string{`"name": "2026-03-01"`, `"percent": 100`})
	require.NotContains(t, markdown+data, "SECRET", "expected no text of another project")
	require.NotContains(t, markdown+data, "secret", "expected no name of another project")
}

func TestCommand_Run_reports_what_the_runs_spent(t *testing.T) {
	root := project(t).Path(".")
	projects := testsetup.NewProjects(t)
	projects.Meta(shopRun, "bjornstack:reviewer-spec", "Spec review dk-1")
	projects.Transcript(shopRun, testsetup.Line{
		Type: "assistant", Timestamp: "2026-03-01T09:05:00Z", Cwd: root, Entrypoint: "cli", Model: "claude-sonnet-5-6",
		Content: testsetup.TextBlocks("NO_FINDINGS"), ID: "m1", Usage: map[string]any{"input_tokens": 1_000_000},
	}.JSON(t))
	step := stepper(t, root, projects.Dir())
	_, err := step("collect")
	require.NoError(t, err, "setup: collect")
	next, err := step("next")
	require.NoError(t, err, "setup: ask for the next batch")
	testsetup.WriteFile(t, said(t, next, "answer"), `{"groups": [], "findings": [], "no_findings": ["a1"]}`)

	printed, err := step("report")

	require.NoError(t, err)
	assertHolds(t, read(t, filepath.Join(said(t, printed, "worktree"), "docs", "review-findings", "2026-03-01.md")),
		[]string{"- total: $2.00\n", "- subagents: $2.00\n", "- claude-sonnet-5-6: $2.00\n"})
}

func TestCommand_Run_gives_a_second_report_of_the_day_its_own_name(t *testing.T) {
	repo := project(t)
	step := collected(t, repo.Path("."), 0)
	answerBoth(t, step)
	first, err := step("report")
	require.NoError(t, err, "setup: write the first report")
	worktree := said(t, first, "worktree")
	repo.Git("-C", worktree, "add", "docs")
	repo.Git("-C", worktree, "commit", "--quiet", "--message", "Add the report")

	second, err := step("report")

	require.NoError(t, err)
	require.Equal(t, "2026-03-01-2", said(t, second, "report"), "expected the second name")
}

func TestCommand_Run_writes_no_report_while_a_run_is_not_sorted(t *testing.T) {
	cases := []struct {
		name, title string
		runs        []string
	}{
		{name: "counts the runs of a batch with no answer"},
		{name: "refuses a title with a slash", title: "and/or", runs: []string{"a1"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := project(t).Path(".")
			step := collected(t, root, 0)
			answerIf(t, step, c.runs, c.title)

			printed, err := step("report")

			require.ErrorContains(t, err, "2 runs were not sorted", "expected the runs counted")
			require.ErrorContains(t, err, "batch-001.json", "expected the batch named")
			require.Empty(t, printed, "expected nothing printed")
			require.NoDirExists(t, filepath.Join(root, ".claude"), "expected nothing written")
		})
	}
}

func TestCommand_Run_asks_for_collect_first(t *testing.T) {
	cases := []struct {
		name, verb string
	}{
		{name: "does for next", verb: "next"},
		{name: "does for report", verb: "report"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			step := stepper(t, t.TempDir(), t.TempDir())

			_, err := step(c.verb)

			require.ErrorContains(t, err, "run bs-review-retro collect first", "expected to be told what to do")
		})
	}
}

// answerIf answers the next batch for each of runs.
func answerIf(t *testing.T, step func(args ...string) (string, error), runs []string, title string) {
	t.Helper()
	for _, run := range runs {
		sortNext(t, step, run, title)
	}
}

// answerBoth answers the one batch that holds both runs.
func answerBoth(t *testing.T, step func(args ...string) (string, error)) {
	t.Helper()
	printed, err := step("next")
	require.NoError(t, err, "setup: ask for the next batch")
	testsetup.WriteFile(t, said(t, printed, "answer"), `{"groups": [], "findings": [], "no_findings": ["a1", "a2"]}`)
}

// read is what the file holds.
func read(t *testing.T, file string) string {
	t.Helper()
	data, err := os.ReadFile(file)
	require.NoError(t, err)

	return string(data)
}
