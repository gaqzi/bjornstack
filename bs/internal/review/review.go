// Package review finds the reviews among the subagents of sessions: what a
// run of a reviewer is, what its reports are and which of them are reviews.
// It holds no rule on how a finding is judged.
package review

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/gaqzi/bjornstack/bs/internal/transcript"
)

// Kind says what a report is.
type Kind string

const (
	// First is a reviewer's first pass on a piece of work.
	First Kind = "review"
	// FixRound is any later report on the same work.
	FixRound Kind = "fix round"
)

// Report is what a reviewer reported in one turn.
type Report struct {
	Time time.Time `json:"time"`
	Text string    `json:"text"`
	Kind Kind      `json:"kind"`
}

// Run is one reviewer transcript with a report.
type Run struct {
	ID          string   `json:"id"`
	Reviewer    string   `json:"reviewer"`
	Project     string   `json:"project"`
	Named       bool     `json:"named"`
	ProjectKey  string   `json:"project_key"`
	Session     string   `json:"session"`
	Description string   `json:"description"`
	Model       string   `json:"model"`
	Reports     []Report `json:"reports"`
	// CoordinatorMessages are what the coordinator said after the brief.
	CoordinatorMessages []string `json:"coordinator_messages"`
	// Notes are the commands of its session that wrote a note on a bead its
	// description names.
	Notes []string `json:"notes"`
	// USD is what the whole run used, at list prices. It is left to the caller.
	USD float64 `json:"usd,omitzero"`
}

// Collection is the runs with a report and the counts of what they hold.
type Collection struct {
	Runs               []Run
	Reviews, FixRounds int
	// Headless and NoTranscript are the runs left out, and StillRunning those
	// with no report yet.
	Headless, NoTranscript, StillRunning int
	// Unreadable are the transcripts of the runs with no report.
	Unreadable []string
	// Projects are the folders of the projects with a run that is not left
	// out, one for each such run.
	Projects []string
}

// Counts are how many of each thing a collection holds.
type Counts struct {
	Reviews      int `json:"reviews"`
	FixRounds    int `json:"fix_rounds"`
	Headless     int `json:"headless"`
	NoTranscript int `json:"no_transcript"`
	Unreadable   int `json:"unreadable"`
	StillRunning int `json:"still_running"`
}

// Counts returns the counts of the collection.
func (c Collection) Counts() Counts {
	return Counts{
		Reviews: c.Reviews, FixRounds: c.FixRounds, Headless: c.Headless, NoTranscript: c.NoTranscript,
		Unreadable: len(c.Unreadable), StillRunning: c.StillRunning,
	}
}

// Between returns the collection with only the reports written after after and
// no later than upTo, and the runs that have one, counted again. The runs left
// out stay counted.
func (c Collection) Between(after, upTo time.Time) Collection {
	runs := c.Runs
	c.Runs, c.Reviews, c.FixRounds = nil, 0, 0
	for _, run := range runs {
		run.Reports = slices.DeleteFunc(slices.Clone(run.Reports), func(report Report) bool {
			return !report.Time.After(after) || report.Time.After(upTo)
		})
		if len(run.Reports) > 0 {
			c.count(run)
			c.Runs = append(c.Runs, run)
		}
	}

	return c
}

// reviewerPrefix starts the agent type of every reviewer.
const reviewerPrefix = "bjornstack:reviewer-"

// IsReviewer says whether agentType is that of a reviewer.
func IsReviewer(agentType string) bool {
	switch agentType {
	case reviewerPrefix + "spec", reviewerPrefix + "quality", reviewerPrefix + "security":
		return true
	}

	return false
}

// readable matches a text block that is part of a report.
var readable = regexp.MustCompile(`(?i)NO_FINDINGS|no new findings|\bmust\b|\bshould\b`)

// Collect returns what the reviewers among agents reported. The runs of a
// project in named, which holds project folders, carry its name. now tells a
// run that is still being written from one with no report.
func Collect(agents []transcript.Agent, named []string, now time.Time) Collection {
	var got Collection
	// A reviewer's earlier run in a session makes a later one on a fix a fix
	// round, so they are taken in the order they started.
	agents = slices.SortedStableFunc(slices.Values(agents), func(a, b transcript.Agent) int {
		return started(a).Compare(started(b))
	})
	ran := map[[2]string]bool{}
	for _, agent := range agents {
		switch {
		case agent.Missing:
			got.NoTranscript++
			continue
		case headless(agent):
			got.Headless++
			continue
		}
		got.Projects = append(got.Projects, projectOf(agent))
		run := describe(agent, named)
		again := [2]string{agent.Session, agent.Type}
		run.read(agent.Lines, ran[again] && onFix(agent))
		ran[again] = true
		switch {
		case len(run.Reports) > 0:
			got.count(run)
			got.Runs = append(got.Runs, run)
		case now.Sub(ended(agent)) < quiet:
			got.StillRunning++
		default:
			got.Unreadable = append(got.Unreadable, agent.Path)
		}
	}
	slices.SortFunc(got.Runs, func(a, b Run) int {
		return cmp.Or(
			cmp.Compare(a.Session, b.Session),
			cmp.Compare(a.Reviewer, b.Reviewer),
			a.Reports[0].Time.Compare(b.Reports[0].Time),
		)
	})

	return got
}

// ProjectOf returns the folder of the project that cwd is in: cwd without
// what is in a worktree or a dispatch folder of it.
func ProjectOf(cwd string) string {
	for _, part := range []string{"/.claude/worktrees/", "/.dispatch/"} {
		cwd, _, _ = strings.Cut(cwd, part)
	}

	return cwd
}

// KeyOf is all that a report says of a project that is not named: a key of its
// folder.
func KeyOf(project string) string {
	key := sha256.Sum256([]byte(project))

	return hex.EncodeToString(key[:])[:12]
}

// quiet is how long after its last line a run with no report is still taken
// to be running.
const quiet = time.Hour

// headless says whether agent is of a session that nobody sat at, such as an
// eval or a trial run.
func headless(agent transcript.Agent) bool {
	return slices.ContainsFunc(agent.Lines, func(line transcript.Line) bool {
		return line.Entrypoint != "" && line.Entrypoint != "cli"
	})
}

// ended is the time of the last line of agent that has one.
func ended(agent transcript.Agent) time.Time {
	for _, line := range slices.Backward(agent.Lines) {
		if !line.Time.IsZero() {
			return line.Time
		}
	}

	return time.Time{}
}

// started is the time of the first line of agent that has one.
func started(agent transcript.Agent) time.Time {
	for _, line := range agent.Lines {
		if !line.Time.IsZero() {
			return line.Time
		}
	}

	return time.Time{}
}

// fixDiff matches the name of a fix's diff, and fixWork a description of a
// run on a fix.
var (
	fixDiff = regexp.MustCompile(`fix-[0-9]+\.diff`)
	fixWork = regexp.MustCompile(`(?i)re-review|rebase`)
)

// onFix says whether agent was given a fix to review.
func onFix(agent transcript.Agent) bool {
	if fixWork.MatchString(agent.Description) {
		return true
	}
	for _, line := range agent.Lines {
		if line.Type == "user" && len(line.Texts) > 0 {
			return fixDiff.MatchString(strings.Join(line.Texts, "\n"))
		}
	}

	return false
}

// count counts the reports of run.
func (c *Collection) count(run Run) {
	for _, report := range run.Reports {
		if report.Kind == First {
			c.Reviews++
		} else {
			c.FixRounds++
		}
	}
}

// coordinatorStarts starts a user message the coordinator sent to a reviewer
// after its brief, which ends the turn before it.
const coordinatorStarts = "The coordinator sent a message while you were"

// read takes from lines the model, the coordinator's messages and the reports
// of the turns that have one: the first is the review, unless the whole run
// is on a fix.
func (r *Run) read(lines []transcript.Line, onFix bool) {
	var turn Report
	end := func() {
		if turn.Text == "" {
			return
		}
		turn.Kind = First
		if onFix || len(r.Reports) > 0 {
			turn.Kind = FixRound
		}
		r.Reports = append(r.Reports, turn)
		turn = Report{}
	}
	for _, line := range lines {
		switch {
		case line.Type == "assistant":
			// The harness writes some lines itself, such as for an API error.
			if line.Model != "<synthetic>" {
				r.Model = line.Model
			}
			turn.add(line)
		case line.Type == "user" && len(line.Texts) > 0 && strings.HasPrefix(line.Texts[0], coordinatorStarts):
			end()
			r.CoordinatorMessages = append(r.CoordinatorMessages, strings.Join(line.Texts, "\n\n"))
		}
	}
	end()
}

// add adds to the report the readable texts of line. Its time is that of the
// last.
func (r *Report) add(line transcript.Line) {
	for _, text := range line.Texts {
		switch {
		case !readable.MatchString(text):
			continue
		case r.Text == "":
			r.Text = text
		default:
			r.Text += "\n\n" + text
		}
		r.Time = line.Time
	}
}

// projectOf returns the folder of the project of agent, that of its first
// line that says where it is.
func projectOf(agent transcript.Agent) string {
	if i := slices.IndexFunc(agent.Lines, func(line transcript.Line) bool { return line.Cwd != "" }); i >= 0 {
		return ProjectOf(agent.Lines[i].Cwd)
	}

	return ""
}

// describe returns what the run of agent is, without its reports.
func describe(agent transcript.Agent, named []string) Run {
	project := projectOf(agent)
	run := Run{
		ID:          agent.ID,
		Reviewer:    strings.TrimPrefix(agent.Type, reviewerPrefix),
		Project:     "another project",
		Named:       slices.Contains(named, project),
		ProjectKey:  KeyOf(project),
		Session:     agent.Session,
		Description: agent.Description,
		Notes:       notes(agent.SessionCommands, agent.Description),
	}
	if run.Named {
		run.Project = filepath.Base(project)
	}

	return run
}
