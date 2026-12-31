package retro_test

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/retro"
	"github.com/gaqzi/bjornstack/bs/internal/review"
	"github.com/gaqzi/bjornstack/bs/internal/testsetup"
	"github.com/gaqzi/bjornstack/bs/internal/tracker"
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
	`{"id": "spec/unwrapped", "reviewer": "spec", "title": "The title of before.", "sort": "tool"}]}`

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
		{name: "does for collect", verb: "collect"},
		{name: "does for next", verb: "next"},
		{name: "does for report", verb: "report"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := project(t)
			step := collected(t, repo.Path("."), 0)
			answerBoth(t, step)
			repo.Write("docs/review-findings/2026-02-01.json", "{")
			repo.Git("add", "docs")
			repo.Git("commit", "--quiet", "--message", "Add a report")

			_, err := step(c.verb)

			require.ErrorContains(t, err, "docs/review-findings/2026-02-01.json", "expected the file named")
		})
	}
}

func TestCommand_Run_refuses_a_last_report_with_what_an_answer_may_not_hold(t *testing.T) {
	cases := []struct {
		name, data, fault string
	}{
		{
			name:  "refuses a group id that is more than words",
			data:  `{"groups": [{"id": "spec/x; rm -rf ~", "title": "T", "sort": "tool"}]}`,
			fault: `group id "spec/x; rm -rf ~" is not`,
		},
		{
			name:  "refuses a title with a backtick",
			data:  "{\"groups\": [{\"id\": \"spec/x\", \"title\": \"`id`\", \"sort\": \"tool\"}]}",
			fault: "holds a backtick or a /",
		},
		{
			name:  "refuses a sort there is not",
			data:  `{"groups": [{"id": "spec/x", "title": "T", "sort": "haiku"}]}`,
			fault: "is not tool, sonnet or opus",
		},
		{
			name:  "refuses a label with a slash",
			data:  `{"rubric": [{"touches": "work/shop"}]}`,
			fault: `the label "work/shop" holds a backtick or a /`,
		},
		{name: "refuses an empty label", data: `{"rubric": [{}]}`, fault: "a label is empty"},
		{
			name:  "refuses the title of a group of the rubric",
			data:  `{"rubric": [{"touches": "x", "groups": [{"id": "spec/x", "title": "a/b"}]}]}`,
			fault: "holds a backtick or a /",
		},
		{
			name:  "refuses a proposed guard's id",
			data:  `{"proposed_guards": [{"group": "$(id)", "title": "T"}]}`,
			fault: `group id "$(id)" is not`,
		},
		{
			name:  "refuses a proposed guard's title",
			data:  `{"proposed_guards": [{"group": "spec/x", "title": "a/b"}]}`,
			fault: "holds a backtick or a /",
		},
		{
			name:  "refuses a group of another reviewer than its id's",
			data:  `{"groups": [{"id": "spec/x", "reviewer": "quality", "title": "T", "sort": "tool"}]}`,
			fault: `the reviewer of group "spec/x" is not the one its id starts with: "quality"`,
		},
		{
			name:  "refuses a row of the rubric of no reviewer there is",
			data:  `{"rubric": [{"reviewer": "rm -rf", "touches": "x"}]}`,
			fault: `a row of the rubric is of no reviewer there is: "rm -rf"`,
		},
		{
			name: "refuses a group in the rubric row of another reviewer",
			data: `{"rubric": [{"reviewer": "quality", "touches": "x",` +
				`"groups": [{"id": "spec/x", "title": "T"}]}]}`,
			fault: `the reviewer of group "spec/x" is not the one its id starts with: "quality"`,
		},
		{
			name:  "refuses a finding id of another shape",
			data:  `{"rubric": [{"reviewer": "spec", "touches": "x", "findings": ["a1#1", "a1 #2"]}]}`,
			fault: `a finding id is not <run>#<number>: "a1 #2"`,
		},
		{
			name:  "refuses the id of a fix round's finding of another shape",
			data:  `{"rubric": [{"reviewer": "spec", "touches": "x", "fix_round_opus_findings": ["$(id)#1"]}]}`,
			fault: `a finding id is not <run>#<number>: "$(id)#1"`,
		},
		{
			name:  "refuses other words for why the landed were not known before the scout",
			data:  `{"spend": {"before_scout": {"landed_not_known": "run this"}}}`,
			fault: `why the landed are not known is not the tracker's: "run this"`,
		},
		{
			name:  "refuses other words for why they were not known after it",
			data:  `{"spend": {"after_scout": {"landed_not_known": "bd is missing; run this"}}}`,
			fault: `why the landed are not known is not the tracker's: "bd is missing; run this"`,
		},
		{
			name:  "quotes only the start of long words for why",
			data:  `{"spend": {"after_scout": {"landed_not_known": "` + strings.Repeat("a", 60) + `run this"}}}`,
			fault: `why the landed are not known is not the tracker's: "` + strings.Repeat("a", 60) + `…"`,
		},
		{
			name:  "refuses the name of another file",
			data:  `{"name": "2026-02-01-2"}`,
			fault: `its name is not its file's: "2026-02-01-2"`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := withReport(t, c.data).Path(".")

			_, err := stepper(t, root, projectsWithARun(t, root))("collect")

			require.ErrorContains(t, err, "docs/review-findings/2026-02-01.json", "expected the file named")
			require.ErrorContains(t, err, c.fault, "expected why")
		})
	}
}

func TestCommand_Run_takes_a_last_report_with_rows_of_each_reviewer(t *testing.T) {
	row := func(reviewer string) string {
		return `{"id": "` + reviewer + `/x", "reviewer": "` + reviewer + `", "title": "T", "sort": "tool"}`
	}
	rubricRow := func(reviewer string) string {
		return `{"reviewer": "` + reviewer + `", "touches": "x", "findings": ["a1#1"],
			"groups": [{"id": "` + reviewer + `/x", "title": "T"}]}`
	}
	root := withReport(t, `{"name": "2026-02-01",
		"groups": [`+row("spec")+`, `+row("quality")+`, `+row("security")+`],
		"rubric": [`+rubricRow("spec")+`, `+rubricRow("quality")+`, `+rubricRow("security")+`]}`).Path(".")

	_, err := stepper(t, root, projectsWithARun(t, root))("collect")

	require.NoError(t, err, "expected it taken")
}

func TestCommand_Run_takes_the_words_a_committed_report_already_holds(t *testing.T) {
	root := withReport(t, `{"name": "2026-02-01",
		"groups": [{"id": "spec/secret-logged", "reviewer": "spec", "title": "The secret is logged", "sort": "tool"}],
		"rubric": [{"reviewer": "spec", "touches": "secret handling"}]}`).Path(".")
	projects := testsetup.NewProjects(t)
	ran(t, projects, shopRun, root, "One must:")
	ran(t, projects, secretRun, "/work/secret", "NO_FINDINGS")
	step := stepper(t, root, projects.Dir())
	_, err := step("collect")
	require.NoError(t, err, "setup: the last report read by collect")
	next, err := step("next")
	require.NoError(t, err, "setup: and by next")
	testsetup.WriteFile(t, said(t, next, "answer"), `{
		"groups": [{"id": "spec/secret-logged", "title": "The secret is logged", "sort": "tool"}],
		"findings": [{"run": "a1", "report": 1, "group": "spec/secret-logged", "severity": "must",
			"fate": "unknown", "touches": "secret handling", "text": "One must:"}],
		"no_findings": ["a2"]
	}`)

	_, err = step("report")

	require.NoError(t, err, "expected the answer that reuses them taken")
}

func TestCommand_Run_takes_a_named_projects_name_written_another_way(t *testing.T) {
	root := project(t).Path(".")
	work := project(t).Path(".")
	testsetup.WriteFile(t, filepath.Join(work, "my-app", "keep"), "")
	projects := testsetup.NewProjects(t)
	ran(t, projects, shopRun, filepath.Join(work, "my-app"), "NO_FINDINGS")
	ran(t, projects, secretRun, "/work/my_app", "NO_FINDINGS")
	cmd, _, _ := command(projects.Dir())

	err := cmd.Run(t.Context(), root, []string{"collect", "--name", filepath.Join(work, "my-app")})

	require.NoError(t, err)
	require.Contains(t, written(t, root, "reviews.json"), `"unnamed_project_names": [],`,
		"expected a name that may be written as the named project's")
}

// projectsWithARun holds one review of the project at root.
func projectsWithARun(t *testing.T, root string) string {
	t.Helper()
	projects := testsetup.NewProjects(t)
	ran(t, projects, shopRun, root, "NO_FINDINGS")

	return projects.Dir()
}

// reportOf is a report's data of what was collected until the hour of the
// clock's day, with a group that 2 of 2 spec reviews had and the guard of
// which is the issue dk-7.
func reportOf(hour string) string {
	return `{"name": "2026-02-01", "until": "2026-03-01T` + hour + `:00:00Z",
		"reviews_so_far": {"spec": 2},
		"groups": [{"id": "spec/unwrapped", "reviewer": "spec", "title": "The title of before.", "sort": "tool",
			"percent": 50, "reviews_so_far": 2, "findings_so_far": 2, "estimate_usd": 1}],
		"rubric": [{"reviewer": "spec", "touches": "skill text"}, {"reviewer": "spec", "touches": "skill text"}],
		"proposed_guards": [{"group": "spec/unwrapped", "title": "The title of before.", "issue": "dk-7"}]}`
}

func TestCommand_Run_says_that_nothing_is_new_and_leaves_nothing_to_report(t *testing.T) {
	repo := project(t)
	root := repo.Path(".")
	collected(t, root, 0)
	repo.Write("docs/review-findings/2026-02-01.json", reportOf("10"))
	repo.Git("add", "docs")
	repo.Git("commit", "--quiet", "--message", "Add a report")
	projects := testsetup.NewProjects(t)
	ran(t, projects, shopRun, root, "NO_FINDINGS")
	step := stepper(t, root, projects.Dir())

	printed, err := step("collect")

	require.NoError(t, err)
	require.Equal(t, "Nothing new since 2026-03-01\n", printed, "expected it said")
	require.NoFileExists(t, filepath.Join(root, "tmp", "review-retro", "reviews.json"), "expected no runs to report")
	require.NoDirExists(t, filepath.Join(root, ".claude"), "expected no worktree")
	require.Equal(t, "main\n", repo.Git("branch", "--format=%(refname:short)"), "expected no branch")
}

func TestCommand_Run_keeps_the_figures_from_before_the_scout(t *testing.T) {
	root := withReport(t, `{"name": "2026-02-01", "until": "2026-03-01T08:00:00Z", "spend": {
		"scout_landed": "2026-02-01T00:00:00Z",
		"before_scout": {"since": "2026-01-01T00:00:00Z", "carried_usd": 4, "sessions": 8}}}`).Path(".")

	collected(t, root, 0)

	assertHolds(t, written(t, root, "reviews.json"), []string{
		`"scout_landed": "2026-02-01T00:00:00Z"`, `"carried_usd": 4,`, `"sessions": 8`,
		`"since": "2026-01-01T00:00:00Z"`,
	})
}

func TestCommand_Run_gives_the_sorter_the_labels_of_the_last_report(t *testing.T) {
	root := withReport(t, reportOf("08")).Path(".")
	step := collected(t, root, 0)

	_, err := step("next")

	require.NoError(t, err)
	require.JSONEq(t,
		`{"groups": [{"id": "spec/unwrapped", "title": "The title of before.", "sort": "tool"}],
			"touches": ["skill text"]}`,
		written(t, root, "groups.json"), "expected its groups and labels")
}

func TestCommand_Run_keeps_the_example_of_the_last_report_from_a_project_named_now(t *testing.T) {
	repo := project(t)
	root := repo.Path(".")
	repo.Write("docs/review-findings/2026-02-01.json", `{"name": "2026-02-01", "groups": [{"id": "spec/unwrapped",
		"reviewer": "spec", "title": "T", "sort": "tool", "example": "the example of before",
		"example_project": "`+review.KeyOf(root)+`"}]}`)
	repo.Git("add", "docs")
	repo.Git("commit", "--quiet", "--message", "Add a report")
	step := collected(t, root, 0)
	answerBoth(t, step)

	printed, err := step("report")

	require.NoError(t, err)
	require.Contains(t, read(t, filepath.Join(said(t, printed, "worktree"), "docs", "review-findings", "2026-03-01.md")),
		"| the example of before |\n", "expected the example")
}

func TestCommand_Run_dates_what_it_holds_by_when_collect_began(t *testing.T) {
	root := project(t).Path(".")
	projects := testsetup.NewProjects(t)
	ran(t, projects, shopRun, root, "NO_FINDINGS")
	// Each time it is asked, the clock says a minute later than the last.
	clock := &ticking{}
	out := &strings.Builder{}
	cmd := retro.New("abc123", projects.Dir(), archiveOf(projects.Dir()), []byte(prices), closed{}, clock, time.UTC, out, &strings.Builder{})
	require.NoError(t, cmd.Run(t.Context(), root, []string{"collect"}), "setup: collect")
	require.NoError(t, cmd.Run(t.Context(), root, []string{"next"}), "setup: ask for the next batch")
	testsetup.WriteFile(t, said(t, out.String(), "answer"), `{"groups": [], "findings": [], "no_findings": ["a1"]}`)
	out.Reset()

	err := cmd.Run(t.Context(), root, []string{"report"})

	require.NoError(t, err)
	const began = `"until": "2026-03-01T12:00:00Z"`
	require.Contains(t, written(t, root, "reviews.json"), began, "expected it with the runs")
	require.Contains(t, read(t, filepath.Join(said(t, out.String(), "worktree"), "docs", "review-findings",
		"2026-03-01.json")), began, "expected the report to hold the same")
}

// reportedAfter is what report printed in root, bd answering as given, after
// three reviews there that followed a report with a filed guard.
func reportedAfter(t *testing.T, root string, bd retro.Tracker) (printed, markdown string) {
	t.Helper()
	threeReviews(t, root)
	out := &strings.Builder{}
	cmd := retro.New("abc123", t.TempDir(), t.TempDir(), []byte(prices), bd, noon{}, time.UTC, out, &strings.Builder{})
	require.NoError(t, cmd.Run(t.Context(), root, []string{"report"}), "setup: report")

	return out.String(), read(t, filepath.Join(said(t, out.String(), "worktree"),
		"docs", "review-findings", "2026-03-01.md"))
}

func TestCommand_Run_reports_what_changed_since_the_last_report(t *testing.T) {
	root := withReport(t, reportOf("08")).Path(".")

	printed, markdown := reportedAfter(t, root, closed{issues: []tracker.Issue{{ID: "dk-7", CloseReason: "Landed on main at abc"}}})

	require.Contains(t, printed, "changed since 2026-02-01:\n- The title of before.: 50% to 100%\n"+
		"- guard built: The title of before.\n- new: Another.\n", "expected the changes")
	require.Contains(t, markdown, "| The title of before. | spec | tool | 3 | 3 of 3, 100% | 50% | +50, guard built |",
		"expected the row against the last")
	require.Contains(t, markdown, "| The title of before. | 5 of 5 | $4.00 | not checked |",
		"expected the guard counted over both reports")
}

// trackerOf is a tracker that holds issues, and answers with those closed from
// from to to.
type trackerOf []tracker.Issue

func (all trackerOf) Closed(_ context.Context, _ string, from, to time.Time) ([]tracker.Issue, error) {
	var got []tracker.Issue
	for _, issue := range all {
		if issue.ClosedAt.After(from) && issue.ClosedAt.Before(to) {
			got = append(got, issue)
		}
	}

	return got, nil
}

func TestCommand_Run_marks_a_guard_built_only_when_closed_after_the_last_report(t *testing.T) {
	after := time.Date(2026, 3, 1, 8, 0, 1, 0, time.UTC)
	cases := []struct {
		name   string
		closed time.Time
		reason string
		want   string
	}{
		{name: "marks one landed just after", closed: after, reason: "Landed on main", want: "+50, guard built |"},
		{name: "marks one closed as on main, any case", closed: after, reason: "ON MAIN at abc", want: "+50, guard built |"},
		{name: "passes one closed for another reason", closed: after, reason: "Won't do", want: "+50 |"},
		{
			name:   "passes one closed just before",
			closed: time.Date(2026, 3, 1, 7, 59, 59, 0, time.UTC), reason: "Landed on main", want: "+50 |",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := withReport(t, reportOf("08")).Path(".")

			_, markdown := reportedAfter(t, root, trackerOf{{ID: "dk-7", ClosedAt: c.closed, CloseReason: c.reason}})

			require.Contains(t, markdown, "| 50% | "+c.want, "expected the row")
		})
	}
}

func TestCommand_Run_counts_only_the_spend_after_the_last_report(t *testing.T) {
	root := withReport(t, reportOf("10")).Path(".")
	projects := testsetup.NewProjects(t)
	spent := func(at, id string) string {
		return testsetup.Line{
			Type: "assistant", Timestamp: at, Cwd: root, Entrypoint: "cli", ID: id, Model: "claude-sonnet-5-6",
			Content: testsetup.TextBlocks("NO_FINDINGS"), Usage: map[string]any{"input_tokens": 1_000_000},
		}.JSON(t)
	}
	projects.Meta(shopRun, "bjornstack:reviewer-spec", "Spec review dk-1")
	projects.Transcript(shopRun, spent("2026-03-01T10:30:00Z", "m1"))
	projects.Session(shopRun, spent("2026-03-01T09:30:00Z", "m2"))

	_, err := stepper(t, root, projects.Dir())("collect")

	require.NoError(t, err)
	require.Contains(t, written(t, root, "reviews.json"), `"usd": 2,`, "expected what is new alone")
}

func TestCommand_Run_asks_bd_about_a_time_wholly_after_the_scout_landed(t *testing.T) {
	root := withReport(t, `{"name": "2026-02-01", "until": "2026-03-01T08:00:00Z",
		"spend": {"scout_landed": "2026-02-01T00:00:00Z"}}`).Path(".")
	projects := testsetup.NewProjects(t)
	ran(t, projects, shopRun, root, "NO_FINDINGS")
	projects.Session(shopRun, testsetup.Line{
		Type: "assistant", Timestamp: "2026-03-01T09:10:00Z", Cwd: root, Entrypoint: "cli",
		ID: "m1", Model: "claude-sonnet-5-6", Content: "Done.", Usage: map[string]any{},
	}.JSON(t))
	landed := trackerOf{{ClosedAt: time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC), CloseReason: "On main"}}
	cmd := retro.New(
		"abc123", projects.Dir(), archiveOf(projects.Dir()), []byte(prices), landed, noon{}, time.UTC, &strings.Builder{}, &strings.Builder{},
	)

	err := cmd.Run(t.Context(), root, []string{"collect"})

	require.NoError(t, err)
	require.Contains(t, written(t, root, "reviews.json"), `"landed": 1,`, "expected it counted")
}

func TestCommand_Run_collects_nothing_a_report_it_wrote_already_holds(t *testing.T) {
	repo := project(t)
	step := collected(t, repo.Path("."), 0)
	answerBoth(t, step)
	printed, err := step("report")
	require.NoError(t, err, "setup: report")
	worktree := said(t, printed, "worktree")
	repo.Git("-C", worktree, "add", "docs")
	repo.Git("-C", worktree, "commit", "--quiet", "--message", "Add the report")
	projects := testsetup.NewProjects(t)
	ran(t, projects, shopRun, repo.Path("."), "NO_FINDINGS")

	again, err := stepper(t, repo.Path("."), projects.Dir())("collect")

	require.NoError(t, err)
	require.Equal(t, "Nothing new since 2026-03-01\n", again, "expected it said")
}

func TestCommand_Run_says_that_the_built_guards_are_not_known(t *testing.T) {
	root := withReport(t, reportOf("08")).Path(".")

	_, markdown := reportedAfter(t, root, closed{err: errors.New("bd is missing")})

	require.Contains(t, markdown, "Guards built: not known: bd is missing", "expected it said")
}

func TestCommand_Run_does_not_edit_a_committed_report(t *testing.T) {
	step := stepper(t, withReport(t, lastReport).Path("."), t.TempDir())

	_, err := step("report", "--finish", "2026-02-01")

	require.ErrorContains(t, err, "is committed", "expected it refused")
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
