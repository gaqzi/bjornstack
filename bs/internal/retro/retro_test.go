package retro_test

import (
	"context"
	"errors"
	"os"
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

// noon is the clock of the tests, stopped at when their command runs.
type noon struct{}

func (noon) Now() time.Time {
	return time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
}

// ticking is a clock that says noon when first asked and a minute more each
// time after.
type ticking struct{ asked int }

func (c *ticking) Now() time.Time {
	now := noon{}.Now().Add(time.Duration(c.asked) * time.Minute)
	c.asked++

	return now
}

// ran is a run of a reviewer that said says in the folder cwd.
func ran(t *testing.T, projects *testsetup.Projects, agent testsetup.Subagent, cwd, says string) {
	t.Helper()
	projects.Meta(agent, "bjornstack:reviewer-spec", "Spec review dk-1")
	projects.Transcript(agent,
		testsetup.Line{
			Type: "user", Timestamp: "2026-03-01T09:00:00Z", Cwd: cwd, Entrypoint: "cli", Content: "Review it.",
		}.JSON(t),
		testsetup.Line{
			Type: "assistant", Timestamp: "2026-03-01T09:05:00Z", Cwd: cwd, Entrypoint: "cli",
			Model: "claude-opus-5-5", Content: testsetup.TextBlocks(says),
		}.JSON(t),
	)
}

// command is bs-review-retro reading projects unless told otherwise, and what
// it prints.
func command(projects string) (cmd *retro.Command, stdout, stderr *strings.Builder) {
	stdout, stderr = &strings.Builder{}, &strings.Builder{}

	return retro.New("abc123", projects, archiveOf(projects), []byte(prices), closed{}, noon{}, time.UTC, stdout, stderr), stdout, stderr
}

// closed is a tracker that answers with issues or err, and checks what it is
// asked when it is given a folder.
type closed struct {
	t      *testing.T
	folder string
	issues []tracker.Issue
	err    error
}

func (c closed) Closed(_ context.Context, folder string, from, to time.Time) ([]tracker.Issue, error) {
	if c.t == nil {
		return c.issues, c.err
	}
	since := time.Date(2026, 3, 1, 9, 10, 0, 0, time.UTC)
	if folder != c.folder || !from.Equal(since) || !to.Equal((noon{}).Now()) {
		c.t.Errorf("asked for %s from %s to %s", folder, from, to)
	}

	return c.issues, c.err
}

// prices is a table with no price a test counts on but that of sonnet.
const prices = `{"date": "2026-03-01", "usd_per_million": {"claude-sonnet-5-6": {"input": 2, "output": 10}}}`

// written is what collect wrote under root, in the file name.
func written(t *testing.T, root, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, "tmp", "review-retro", name))
	require.NoError(t, err)

	return string(data)
}

var (
	shopRun   = testsetup.Subagent{Folder: "-work-shop", Session: "s1", ID: "a1"}
	secretRun = testsetup.Subagent{Folder: "-work-secret", Session: "s2", ID: "a2"}
)

func TestCommand_Run_collects_the_reviews_into_the_projects_tmp_folder(t *testing.T) {
	projects, root := testsetup.NewProjects(t), project(t).Path(".")
	ran(t, projects, shopRun, root, "NO_FINDINGS")
	ran(t, projects, secretRun, "/work/secret", "I'll read the file first.")
	cmd, stdout, _ := command(projects.Dir())

	err := cmd.Run(t.Context(), root, []string{"collect"})

	require.NoError(t, err)
	require.Equal(t,
		"reviews: 1\nfix rounds: 0\nleft out, headless: 0\nleft out, no transcript: 0\n"+
			"unreadable: 1\n  "+projects.Path(secretRun)+"\nstill running: 0\n",
		stdout.String(), "expected the counts and the paths of the unreadable")
	require.Equal(t, "*\n", written(t, root, ".gitignore"), "expected git to be told to leave the folder alone")
}

func TestCommand_Run_writes_each_run_with_its_reports(t *testing.T) {
	projects, root := testsetup.NewProjects(t), project(t).Path(".")
	ran(t, projects, secretRun, "/work/secret", "NO_FINDINGS")
	cmd, _, _ := command(projects.Dir())

	err := cmd.Run(t.Context(), root, []string{"collect"})

	require.NoError(t, err)
	require.JSONEq(t, `{"until": "2026-03-01T12:00:00Z", "named_project_keys": ["`+review.KeyOf(root)+`"], "unnamed_project_names": ["secret"], "counts": {"reviews": 1, "fix_rounds": 0, "headless": 0, "no_transcript": 0,
		"unreadable": 0, "still_running": 0},
		"spend": {"prices_date": "2026-03-01", "usd": 0, "main_usd": 0, "subagent_usd": 0, "by_model": [],
			"by_agent_type": [], "scout_runs": 0, "scout_usd": 0,
			"before_scout": {"named_usd": 0, "landed": 0, "carried_usd": 0, "sessions": 0},
			"after_scout": {"named_usd": 0, "landed": 0, "carried_usd": 0, "sessions": 0}},
		"runs": [{
		"id": "a2", "reviewer": "spec", "project": "another project", "named": false,
		"project_key": "2d1f1fca6f4b", "session": "s2", "description": "Spec review dk-1",
		"model": "claude-opus-5-5",
		"reports": [{"time": "2026-03-01T09:05:00Z", "text": "NO_FINDINGS", "kind": "review"}],
		"coordinator_messages": [], "notes": []
	}]}`, written(t, root, "reviews.json"), "expected the run's entry")
}

func TestCommand_Run_prices_what_the_projects_with_a_run_used(t *testing.T) {
	projects, root := testsetup.NewProjects(t), project(t).Path(".")
	// A run with no report yet makes its project one with a run, too.
	ran(t, projects, shopRun, root, "NO_FINDINGS")
	ran(t, projects, secretRun, "/work/secret", "Reading.")
	used := func(cwd, id string) string {
		return testsetup.Line{
			Type: "assistant", Timestamp: "2026-03-01T09:10:00Z", Cwd: cwd, Entrypoint: "cli",
			ID: id, Model: "claude-sonnet-5-6", Content: "Done.",
			Usage: map[string]any{"input_tokens": 1_000_000, "output_tokens": 100_000},
		}.JSON(t)
	}
	projects.Session(shopRun, used(root, "m1"))
	projects.Session(secretRun, used("/work/secret", "m2"))
	projects.Session(testsetup.Subagent{Folder: "-work-none", Session: "s9"}, used("/work/none", "m3"))
	cmd, _, _ := command(projects.Dir())

	err := cmd.Run(t.Context(), root, []string{"collect"})

	require.NoError(t, err)
	require.Contains(t, written(t, root, "reviews.json"), `"usd": 6,`, "expected the spend of both")
}

func TestCommand_Run_fails_when_its_prices_cannot_be_read(t *testing.T) {
	projects, root := testsetup.NewProjects(t), project(t).Path(".")
	ran(t, projects, shopRun, root, "NO_FINDINGS")
	cmd := retro.New(
		"abc123", projects.Dir(), archiveOf(projects.Dir()), []byte("{"), closed{}, noon{}, time.UTC, &strings.Builder{}, &strings.Builder{},
	)

	err := cmd.Run(t.Context(), root, []string{"collect"})

	require.ErrorContains(t, err, "read the prices", "expected to be told")
	require.NoDirExists(t, filepath.Join(root, "tmp"), "expected nothing written")
}

func TestCommand_Run_counts_what_the_named_projects_landed(t *testing.T) {
	landed := []tracker.Issue{{ClosedAt: time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC), CloseReason: "On main"}}
	cases := []struct {
		name  string
		bd    closed
		holds []string
	}{
		{name: "counts them", bd: closed{issues: landed}, holds: []string{`"landed": 1,`}},
		{
			name: "says why they are not known", bd: closed{err: errors.New("bd is missing")},
			holds: []string{`"landed_not_known": "bd is missing",`, `"landed_not_known_in": "`, `"runs": [`, `"after_scout": {
      "named_usd": 0,
      "landed": 0,
      "carried_usd": 0,
      "sessions": 0
    }`},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			projects, root := testsetup.NewProjects(t), project(t).Path(".")
			ran(t, projects, shopRun, root, "NO_FINDINGS")
			projects.Session(shopRun, testsetup.Line{
				Type: "assistant", Timestamp: "2026-03-01T09:10:00Z", Cwd: root, Entrypoint: "cli",
				ID: "m1", Model: "claude-sonnet-5-6", Content: "Done.", Usage: map[string]any{},
			}.JSON(t))
			c.bd.t, c.bd.folder = t, root
			// bd is asked up to when collect began, however long it then took.
			cmd := retro.New(
				"abc123", projects.Dir(), archiveOf(projects.Dir()), []byte(prices), c.bd, &ticking{}, time.UTC, &strings.Builder{}, &strings.Builder{},
			)

			err := cmd.Run(t.Context(), root, []string{"collect"})

			require.NoError(t, err)
			assertHolds(t, written(t, root, "reviews.json"), c.holds)
		})
	}
}

func TestCommand_Run_leaves_what_was_written_after_it_began_for_the_next_collect(t *testing.T) {
	projects, root := testsetup.NewProjects(t), project(t).Path(".")
	ran(t, projects, shopRun, root, "NO_FINDINGS")
	later := testsetup.Subagent{Folder: "-work-shop", Session: "s3", ID: "a3"}
	projects.Meta(later, "bjornstack:reviewer-spec", "Spec review dk-1")
	projects.Transcript(later, testsetup.Line{
		Type: "assistant", Timestamp: "2026-03-01T12:00:01Z", Cwd: root, Entrypoint: "cli",
		Content: testsetup.TextBlocks("NO_FINDINGS"),
	}.JSON(t))
	spent := func(at, id string) string {
		return testsetup.Line{
			Type: "assistant", Timestamp: at, Cwd: root, Entrypoint: "cli", ID: id, Model: "claude-sonnet-5-6",
			Content: "Done.", Usage: map[string]any{"input_tokens": 1_000_000},
		}.JSON(t)
	}
	projects.Session(shopRun, spent("2026-03-01T12:00:00Z", "m1"), spent("2026-03-01T12:00:01Z", "m2"))
	cmd, stdout, _ := command(projects.Dir())

	err := cmd.Run(t.Context(), root, []string{"collect"})

	require.NoError(t, err)
	require.Contains(t, stdout.String(), "reviews: 1\n", "expected the later report left out")
	require.Contains(t, written(t, root, "reviews.json"), `"usd": 2,`, "expected the later spend left out")
}

func TestCommand_Run_hands_the_sorter_the_notes_of_the_session(t *testing.T) {
	projects, root := testsetup.NewProjects(t), project(t).Path(".")
	ran(t, projects, shopRun, root, "One must.")
	projects.Session(shopRun, testsetup.Line{
		Type: "assistant", Timestamp: "2026-03-01T09:10:00Z", Cwd: root, Entrypoint: "cli",
		Content: testsetup.BashCalls(`bd comments add dk-1 "not fixed"`, "bd note dk-9 elsewhere"),
	}.JSON(t))
	cmd, _, _ := command(projects.Dir())

	err := cmd.Run(t.Context(), root, []string{"collect"})

	require.NoError(t, err)
	require.JSONEq(t, `{"notes": [{"number": 1, "text": "bd comments add dk-1 \"not fixed\""}],
		"runs": [{"id": "a1", "reviewer": "spec", "session": "s1",
		"reports": [{"number": 1, "kind": "review", "text": "One must."}], "notes": [1]}]}`,
		written(t, root, "batch-001.json"), "expected the note on the run's bead")
}

func TestCommand_Run_names_the_project_it_is_run_in_and_those_it_is_given(t *testing.T) {
	cases := []struct {
		name, in string
		args     []string
		want     []string
	}{
		{
			name: "names the one it is started in, also from a worktree of it", in: "shop/.claude/worktrees/w1",
			args: []string{"collect"},
			want: []string{`"project": "shop"`, `"project": "another project"`},
		},
		{
			name: "names each given, read from the folder it is started in", in: "shop",
			args: []string{"collect", "--name", "../secret/"},
			want: []string{`"project": "shop"`, `"project": "secret"`},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			projects, work := testsetup.NewProjects(t), project(t).Path(".")
			testsetup.WriteFile(t, filepath.Join(work, c.in, "keep"), "")
			testsetup.WriteFile(t, filepath.Join(work, "secret", "keep"), "")
			ran(t, projects, shopRun, filepath.Join(work, "shop"), "NO_FINDINGS")
			ran(t, projects, secretRun, filepath.Join(work, "secret"), "NO_FINDINGS")
			cmd, _, _ := command(projects.Dir())

			err := cmd.Run(t.Context(), filepath.Join(work, c.in), c.args)

			require.NoError(t, err)
			assertHolds(t, written(t, filepath.Join(work, "shop"), "reviews.json"), c.want)
		})
	}
}

func TestCommand_Run_refuses_to_name_a_folder_that_does_not_exist(t *testing.T) {
	cases := []struct {
		name, folder string
	}{
		{name: "refuses one that is not there", folder: "nosuch"},
		{name: "refuses a file", folder: "README"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			projects, root := testsetup.NewProjects(t), project(t).Path(".")
			ran(t, projects, shopRun, root, "NO_FINDINGS")
			cmd, _, _ := command(projects.Dir())

			err := cmd.Run(t.Context(), root, []string{"collect", "--name", c.folder})

			require.ErrorContains(t, err, "no folder to name at "+filepath.Join(root, c.folder), "expected to be told")
			require.NoDirExists(t, filepath.Join(root, "tmp"), "expected nothing written")
		})
	}
}

func TestCommand_Run_reads_the_folder_given_to_projects(t *testing.T) {
	projects, root := testsetup.NewProjects(t), project(t).Path(".")
	ran(t, projects, shopRun, root, "NO_FINDINGS")
	cmd, stdout, _ := command(t.TempDir())

	err := cmd.Run(t.Context(), root, []string{"collect", "--projects", from(t, root, projects.Dir())})

	require.NoError(t, err)
	require.Contains(t, stdout.String(), "reviews: 1\n", "expected the run of that folder, read from where it is started")
}

// from is the path of dir as read from root.
func from(t *testing.T, root, dir string) string {
	t.Helper()
	path, err := filepath.Rel(root, dir)
	require.NoError(t, err, "setup: the path from root")

	return path
}

func TestCommand_Run_fails_when_it_cannot_write_the_reviews(t *testing.T) {
	projects, root := testsetup.NewProjects(t), project(t).Path(".")
	ran(t, projects, shopRun, root, "NO_FINDINGS")
	testsetup.WriteFile(t, filepath.Join(root, "tmp"), "")
	cmd, stdout, _ := command(projects.Dir())

	err := cmd.Run(t.Context(), root, []string{"collect"})

	require.ErrorContains(t, err, "make the folder of the runs", "expected to be told what failed")
	require.Empty(t, stdout.String(), "expected no counts")
}

func TestCommand_Run_writes_nothing_when_there_is_no_report_to_read(t *testing.T) {
	cases := []struct {
		name, says, fault string
	}{
		{name: "says that there is no transcript", fault: "no review transcript found under %s"},
		{name: "says that no report can be read", says: "Reading.", fault: "no review report can be read (1 tried)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			projects, root := testsetup.NewProjects(t), project(t).Path(".")
			ranIf(t, projects, c.says)
			cmd, stdout, _ := command(projects.Dir())

			err := cmd.Run(t.Context(), root, []string{"collect"})

			require.ErrorContains(t, err, strings.Replace(c.fault, "%s", projects.Dir(), 1), "expected the fault")
			require.Empty(t, stdout.String(), "expected no counts")
			require.NoDirExists(t, filepath.Join(root, "tmp"), "expected nothing written")
		})
	}
}

// ranIf is a run that said says, and none when says is empty.
func ranIf(t *testing.T, projects *testsetup.Projects, says string) {
	t.Helper()
	if says != "" {
		ran(t, projects, shopRun, "/work/shop", says)
	}
}

func TestCommand_Run_answers_about_itself(t *testing.T) {
	cases := []struct {
		name, prints string
		args         []string
	}{
		{name: "prints the commit for --version", args: []string{"--version"}, prints: "bs-review-retro abc123\n"},
		{name: "helps for --help", args: []string{"--help"}, prints: "usage: bs-review-retro"},
		{name: "helps for --help after collect", args: []string{"collect", "--help"}, prints: "usage: bs-review-retro"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cmd, stdout, _ := command(t.TempDir())

			err := cmd.Run(t.Context(), t.TempDir(), c.args)

			require.NoError(t, err)
			require.Contains(t, stdout.String(), c.prints, "expected it to be printed")
		})
	}
}

func TestCommand_Run_refuses_what_it_does_not_take_with_its_usage(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{name: "refuses being given nothing"},
		{name: "refuses a word it does not know", args: []string{"nosuch"}},
		{name: "refuses a flag it does not know", args: []string{"collect", "--nosuch"}},
		{name: "refuses an argument collect does not take", args: []string{"collect", "shop"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cmd, stdout, stderr := command(t.TempDir())

			err := cmd.Run(t.Context(), t.TempDir(), c.args)

			require.ErrorIs(t, err, retro.ErrUsage)
			require.Empty(t, stdout.String(), "expected nothing on stdout")
			require.Contains(t, stderr.String(), "usage: bs-review-retro", "expected the usage")
		})
	}
}

func assertHolds(t *testing.T, got string, parts []string) {
	t.Helper()
	for _, part := range parts {
		require.Contains(t, got, part, "expected it to be there")
	}
}
