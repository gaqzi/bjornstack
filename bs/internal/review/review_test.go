package review_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/review"
	"github.com/gaqzi/bjornstack/bs/internal/transcript"
)

// at is a time of the day the runs of the tests were made.
func at(hour, minute int) time.Time {
	return time.Date(2026, 3, 1, hour, minute, 0, 0, time.UTC)
}

// told is a line of a user message.
func told(when time.Time, texts ...string) transcript.Line {
	return transcript.Line{Type: "user", Time: when, Cwd: "/work/shop", Entrypoint: "cli", Texts: texts}
}

// said is a line of the reviewer's own.
func said(when time.Time, texts ...string) transcript.Line {
	return transcript.Line{
		Type: "assistant", Time: when, Cwd: "/work/shop", Entrypoint: "cli", Model: "claude-opus-5-5", Texts: texts,
	}
}

// run is a run of a reviewer in the session s1.
func run(id, reviewer string, lines ...transcript.Line) transcript.Agent {
	return transcript.Agent{
		ID: id, Session: "s1", Type: "bjornstack:reviewer-" + reviewer, Description: "Review dk-1",
		Path: "/p/agent-" + id + ".jsonl", Lines: lines,
	}
}

func TestCollect_reads_a_run_with_a_report_as_a_review(t *testing.T) {
	agent := run("a1", "spec",
		told(at(10, 0), "Review the phase."),
		said(at(10, 5), "a.go:3: the story says 4, the code says 5. Severity `must`."),
	)

	got := review.Collect([]transcript.Agent{agent}, []string{"/work/shop"}, at(12, 0))

	require.Equal(t, review.Collection{
		Runs: []review.Run{{
			ID: "a1", Reviewer: "spec", Project: "shop", Named: true, ProjectKey: "dbea7844263c",
			Session: "s1", Description: "Review dk-1", Model: "claude-opus-5-5",
			Reports: []review.Report{{
				Time: at(10, 5), Text: "a.go:3: the story says 4, the code says 5. Severity `must`.", Kind: review.First,
			}},
		}},
		Reviews: 1, Projects: []string{"/work/shop"},
	}, got, "expected the run's entry")
}

func TestCollect_takes_the_model_of_the_last_line_a_model_wrote(t *testing.T) {
	failed := said(at(10, 6), "API error.")
	failed.Model = "<synthetic>"
	agent := run("a1", "spec", told(at(10, 0), "Review."), said(at(10, 5), "One must."), failed)

	got := review.Collect([]transcript.Agent{agent}, nil, at(12, 0))

	require.Equal(t, "claude-opus-5-5", got.Runs[0].Model, "expected the model before it")
}

// brief and again are what a coordinator says, first and in a later message.
const (
	brief = "Review the phase."
	again = "The coordinator sent a message while you were working:\nRe-review the fix."
)

func TestCollect_cuts_a_run_into_turns_at_the_coordinators_messages(t *testing.T) {
	cases := []struct {
		name        string
		lines       []transcript.Line
		want        []review.Report
		coordinator []string
		reviews     int
		fixRounds   int
	}{
		{
			name: "takes the report after a coordinator message as a fix round",
			lines: []transcript.Line{
				told(at(10, 0), brief), said(at(10, 5), "One must."),
				told(at(10, 6), again), said(at(10, 9), "Resolved, NO_FINDINGS."),
			},
			want: []review.Report{
				{Time: at(10, 5), Text: "One must.", Kind: review.First},
				{Time: at(10, 9), Text: "Resolved, NO_FINDINGS.", Kind: review.FixRound},
			},
			coordinator: []string{again},
			reviews:     1, fixRounds: 1,
		},
		{
			name: "does not cut at a skill that is loaded or a system notification",
			lines: []transcript.Line{
				told(at(10, 0), brief),
				told(at(10, 1), "Base directory for this skill: /p/quality-review"),
				said(at(10, 5), "One must."),
				told(at(10, 6), "[SYSTEM NOTIFICATION - NOT USER INPUT] A task ended."),
				said(at(10, 7), "I'll read it."),
				said(at(10, 8), "The findings stand: two should."),
			},
			want: []review.Report{
				{Time: at(10, 8), Text: "One must.\n\nThe findings stand: two should.", Kind: review.First},
			},
			reviews: 1,
		},
		{
			name: "passes over a turn with no report",
			lines: []transcript.Line{
				told(at(10, 0), brief), said(at(10, 1), "Waiting for the tests."),
				// The result of a tool has no text of its own.
				told(at(10, 2)),
				told(at(10, 6), again), said(at(10, 9), "One must."),
			},
			want:        []review.Report{{Time: at(10, 9), Text: "One must.", Kind: review.First}},
			coordinator: []string{again},
			reviews:     1,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := review.Collect([]transcript.Agent{run("a1", "quality", c.lines...)}, nil, at(12, 0))

			require.Len(t, got.Runs, 1, "expected the run")
			require.Equal(t, c.want, got.Runs[0].Reports, "expected the reports")
			require.Equal(t, c.coordinator, got.Runs[0].CoordinatorMessages, "expected the coordinator's messages")
			require.Equal(t, []int{c.reviews, c.fixRounds}, []int{got.Reviews, got.FixRounds}, "expected the counts")
		})
	}
}

func TestCollect_hands_a_run_the_notes_on_a_bead_its_description_names(t *testing.T) {
	cases := []struct {
		name, description, command string
		want                       []string
	}{
		{
			name: "takes a comment", description: "Spec review dk-1", command: `bd comments add dk-1 "not fixed"`,
			want: []string{`bd comments add dk-1 "not fixed"`},
		},
		{
			name: "takes a note", description: "Spec review bs-a1b.2", command: "cd x && bd note bs-a1b.2 'deferred'",
			want: []string{"cd x && bd note bs-a1b.2 'deferred'"},
		},
		{
			name: "takes an appended note", description: "Spec review dk-1, round 2",
			command: `bd update dk-1 --append-notes="see dk-1."`, want: []string{`bd update dk-1 --append-notes="see dk-1."`},
		},
		{name: "leaves a command that writes none", description: "Spec review dk-1", command: "bd show dk-1"},
		{name: "leaves a note on another bead", description: "Spec review dk-1", command: "bd note dk-2 x"},
		{name: "leaves a note on a bead under it", description: "Spec review dk-1", command: "bd note dk-1.2 x"},
		{
			name: "takes no word starting re- for a bead", description: "Spec re-review dk-1",
			command: "bd note dk-2 'the re-review found it'",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			agent := reviewed("a1", "spec", 10, brief)
			agent.Description, agent.SessionCommands = c.description, []string{c.command}

			got := review.Collect([]transcript.Agent{agent}, nil, at(12, 0))

			require.Len(t, got.Runs, 1, "expected the run")
			require.Equal(t, c.want, got.Runs[0].Notes, "expected the notes")
		})
	}
}

// reviewed is a run that was told brief at hour and then reported.
func reviewed(id, reviewer string, hour int, brief string) transcript.Agent {
	return run(id, reviewer, told(at(hour, 0), brief), said(at(hour, 5), "NO_FINDINGS"))
}

// described is agent with another description.
func described(agent transcript.Agent, description string) transcript.Agent {
	agent.Description = description

	return agent
}

// of is agent in another session.
func of(agent transcript.Agent, session string) transcript.Agent {
	agent.Session = session

	return agent
}

func TestCollect_takes_a_later_run_on_a_fix_as_fix_rounds(t *testing.T) {
	first := reviewed("a1", "quality", 10, brief)
	cases := []struct {
		name               string
		agents             []transcript.Agent
		reviews, fixRounds int
	}{
		{
			name: "one whose brief names a fix's diff, after lines with no time or text",
			agents: []transcript.Agent{run("a0", "quality",
				told(time.Time{}), told(at(11, 0), "Read /w/fix-1.diff."), said(at(11, 5), "NO_FINDINGS"),
			), first},
			reviews: 1, fixRounds: 1,
		},
		{
			name:    "one described as a re-review",
			agents:  []transcript.Agent{first, described(reviewed("a2", "quality", 11, brief), "Quality Re-Review dk-1")},
			reviews: 1, fixRounds: 1,
		},
		{
			name:    "one described as after the rebase",
			agents:  []transcript.Agent{first, described(reviewed("a2", "quality", 11, brief), "Review after the Rebase")},
			reviews: 1, fixRounds: 1,
		},
		{
			name:    "not one with neither",
			agents:  []transcript.Agent{first, reviewed("a2", "quality", 11, brief)},
			reviews: 2,
		},
		{
			name:    "not the only run of its reviewer in the session, though on a fix",
			agents:  []transcript.Agent{first, reviewed("a2", "security", 11, "Read fix-1.diff.")},
			reviews: 2,
		},
		{
			name:    "not one whose earlier run is of another session",
			agents:  []transcript.Agent{first, of(reviewed("a2", "quality", 11, "Read fix-1.diff."), "s2")},
			reviews: 2,
		},
		{
			name: "not one that is told of the fix's diff after its brief",
			agents: []transcript.Agent{first, run("a2", "quality",
				told(at(11, 0), brief), told(at(11, 1), "Read fix-1.diff."), said(at(11, 5), "NO_FINDINGS"),
			)},
			reviews: 2,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := review.Collect(c.agents, nil, at(12, 0))

			require.Equal(t, []int{c.reviews, c.fixRounds}, []int{got.Reviews, got.FixRounds}, "expected the counts")
		})
	}
}

// from is line, written by a session started as entrypoint.
func from(entrypoint string, line transcript.Line) transcript.Line {
	line.Entrypoint = entrypoint

	return line
}

func TestCollect_counts_the_runs_it_has_no_entry_for(t *testing.T) {
	silent := func(last time.Time) transcript.Agent {
		return run("a1", "spec", told(at(9, 0), brief), said(last, "I'll read the file first."))
	}
	cases := []struct {
		name  string
		agent transcript.Agent
		want  review.Collection
	}{
		{
			name: "leaves out a headless run",
			agent: run("a1", "spec",
				from("sdk-cli", told(at(10, 0), brief)), from("sdk-cli", said(at(10, 5), "NO_FINDINGS")),
			),
			want: review.Collection{Headless: 1},
		},
		{
			name: "leaves out a run with no transcript",
			agent: transcript.Agent{
				ID: "a1", Session: "s1", Type: "bjornstack:reviewer-spec", Path: "/p/agent-a1.jsonl", Missing: true,
			},
			want: review.Collection{NoTranscript: 1},
		},
		{
			name:  "calls a run with no report unreadable when its last line is an hour old",
			agent: silent(at(11, 0)),
			want:  review.Collection{Unreadable: []string{"/p/agent-a1.jsonl"}, Projects: []string{"/work/shop"}},
		},
		{
			name:  "calls it still running when its last line is younger",
			agent: silent(at(11, 1)),
			want:  review.Collection{StillRunning: 1, Projects: []string{"/work/shop"}},
		},
		{
			name: "takes the last line that has a time and an entrypoint as it finds them",
			agent: run("a1", "spec", told(at(9, 0), brief), said(at(11, 1), "Reading."),
				transcript.Line{Type: "summary"}),
			want: review.Collection{StillRunning: 1, Projects: []string{"/work/shop"}},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := review.Collect([]transcript.Agent{c.agent}, nil, at(12, 0))

			require.Equal(t, c.want, got, "expected it to be counted")
		})
	}
}

// in is agent with its lines written in the folder cwd.
func in(agent transcript.Agent, cwd string) transcript.Agent {
	for i := range agent.Lines {
		agent.Lines[i].Cwd = cwd
	}

	return agent
}

func TestCollect_names_only_the_projects_it_is_given(t *testing.T) {
	type project struct {
		name  string
		named bool
		key   string
	}
	cases := []struct {
		name, cwd string
		want      project
	}{
		{
			name: "names one it is given", cwd: "/work/shop",
			want: project{name: "shop", named: true, key: "dbea7844263c"},
		},
		{
			name: "takes a worktree as its project", cwd: "/work/shop/.claude/worktrees/w1/bs",
			want: project{name: "shop", named: true, key: "dbea7844263c"},
		},
		{
			name: "takes a dispatch folder as its project", cwd: "/work/shop/.dispatch/dk-1",
			want: project{name: "shop", named: true, key: "dbea7844263c"},
		},
		{
			name: "calls any other another project", cwd: "/work/secret",
			want: project{name: "another project", key: "2d1f1fca6f4b"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			agent := in(reviewed("a1", "spec", 10, brief), c.cwd)
			agent.Lines = append([]transcript.Line{{Type: "summary"}}, agent.Lines...)

			got := review.Collect([]transcript.Agent{agent}, []string{"/work/shop"}, at(12, 0))

			require.Len(t, got.Runs, 1, "expected the run")
			run := got.Runs[0]
			require.Equal(t, c.want,
				project{name: run.Project, named: run.Named, key: run.ProjectKey}, "expected the project")
		})
	}
}

// ids are the ids of the runs of got, as they are listed.
func ids(got review.Collection) []string {
	var all []string
	for _, run := range got.Runs {
		all = append(all, run.ID)
	}

	return all
}

func TestCollect_orders_the_runs_by_session_reviewer_and_first_report(t *testing.T) {
	agents := []transcript.Agent{
		of(reviewed("a1", "spec", 9, brief), "s2"),
		reviewed("a2", "spec", 11, brief),
		reviewed("a3", "spec", 10, brief),
		reviewed("a4", "quality", 11, brief),
	}

	got := review.Collect(agents, nil, at(12, 0))

	require.Equal(t, []string{"a4", "a3", "a2", "a1"}, ids(got), "expected the order")
}

// texts are the texts of the reports of the runs of got.
func texts(got review.Collection) []string {
	var all []string
	for _, run := range got.Runs {
		for _, report := range run.Reports {
			all = append(all, report.Text)
		}
	}

	return all
}

func TestCollect_takes_as_a_report_what_holds_a_finding_or_says_there_is_none(t *testing.T) {
	cases := []struct {
		name, reviewer, says string
		want                 []string
	}{
		{
			name: "reads a spec finding as its agent file asks for it", reviewer: "spec",
			says: "`a.go:3`: the story says 4, the code says 5. `must`",
			want: []string{"`a.go:3`: the story says 4, the code says 5. `must`"},
		},
		{
			name: "reads a quality finding", reviewer: "quality",
			says: "a.go:3: go.md err-wrap-where: wrap it with the action. Should",
			want: []string{"a.go:3: go.md err-wrap-where: wrap it with the action. Should"},
		},
		{
			name: "reads a security report of no findings", reviewer: "security",
			says: "NO_FINDINGS. The boundary traced is --name.",
			want: []string{"NO_FINDINGS. The boundary traced is --name."},
		},
		{
			name: "reads no new findings", reviewer: "spec",
			says: "All three are fixed, No New Findings.",
			want: []string{"All three are fixed, No New Findings."},
		},
		{name: "passes over a note with neither", reviewer: "spec", says: "I'll read the file first."},
		{name: "takes must and should only as whole words", reviewer: "spec", says: "A mustard shoulder."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			agent := run("a1", c.reviewer, told(at(10, 0), "Review the phase."), said(at(10, 5), c.says))

			got := review.Collect([]transcript.Agent{agent}, nil, at(12, 0))

			require.Equal(t, c.want, texts(got), "expected the reports")
		})
	}
}
