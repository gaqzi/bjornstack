// Package retro is bs-review-retro's command line.
package retro

import (
	"cmp"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gaqzi/bjornstack/bs/internal/review"
	"github.com/gaqzi/bjornstack/bs/internal/sorting"
	"github.com/gaqzi/bjornstack/bs/internal/spend"
	"github.com/gaqzi/bjornstack/bs/internal/tracker"
	"github.com/gaqzi/bjornstack/bs/internal/transcript"
)

const usage = `usage: bs-review-retro [--version | --help]
       bs-review-retro collect [--projects <dir>] [--name <folder>]...
       bs-review-retro next
       bs-review-retro report [--finish <name>]

collect gathers what the reviewers reported in every session transcript
under <dir>, ~/.claude/projects when not given, with the notes their sessions
wrote on the beads they reviewed, and sums what the sessions of the projects
with a run used, at list prices, and asks bd what the named projects landed.
It writes these and the runs to
tmp/review-retro/reviews.json in the project it is run in, the batches to
sort to batch-<nnn>.json beside it, and prints what it read. That project
and each folder given to --name are named there; any other is called
another project.

next names the first batch that has no answer sorting it, the file the
answer goes to and the groups made so far, those of the last report first.
The last report is the newest committed on main or on a review-findings-*
branch.

report writes docs/review-findings/<date>.md and .json from the answers,
in a worktree .claude/worktrees/review-findings-<date> on a branch of the
same name, and commits nothing. It writes the proposed guards to file to
tmp/review-retro/to-file.json. With --finish it adds what came of each, read
from tmp/review-retro/guards.json, to the report of that name.

  --finish <name>   the report to add the outcomes to
  --projects <dir>  where the transcripts are
  --name <folder>   a project to name besides this one
  --version         print the commit bs-review-retro was built from
  --help            print this help
`

// ErrUsage says that the arguments are not ones bs-review-retro takes; Run
// has then already printed how to run it.
var ErrUsage = errors.New("usage")

// Clock tells the current time.
type Clock interface {
	Now() time.Time
}

// Tracker tells the issues closed from from to to in the project in folder.
type Tracker interface {
	Closed(ctx context.Context, folder string, from, to time.Time) ([]tracker.Issue, error)
}

// Command is bs-review-retro.
type Command struct {
	version, projects string
	prices            []byte
	tracker           Tracker
	clock             Clock
	zone              *time.Location
	stdout, stderr    io.Writer
}

// New returns bs-review-retro as built from version, reading the transcripts
// under projects unless told otherwise, pricing what they used by the table in
// prices, asking tracker what was landed, taking the time from clock, giving
// dates as they are in zone and printing to stdout and stderr.
func New(
	version, projects string, prices []byte, tracker Tracker, clock Clock, zone *time.Location,
	stdout, stderr io.Writer,
) *Command {
	return &Command{
		version: version, projects: projects, prices: prices, tracker: tracker, clock: clock, zone: zone,
		stdout: stdout, stderr: stderr,
	}
}

// Run runs bs-review-retro with args in the folder dir, which is absolute. It
// fails with ErrUsage for arguments it does not take. collect writes nothing
// when it finds no review transcript or can read no report, and report nothing
// while a run is not sorted.
func (c *Command) Run(ctx context.Context, dir string, args []string) error {
	var command string
	if len(args) > 0 {
		command, args = args[0], args[1:]
	}
	switch command {
	case "--help", "-h":
		return printTo(c.stdout, usage)
	case "--version":
		return printTo(c.stdout, "bs-review-retro "+c.version+"\n")
	case "collect":
		return c.collect(ctx, dir, args)
	case "next":
		if len(args) > 0 {
			return c.refuse()
		}

		return c.next(ctx, review.ProjectOf(dir))
	case "report":
		return c.reportOrFinish(ctx, review.ProjectOf(dir), args)
	}

	return c.refuse()
}

// refuse says how to run bs-review-retro and returns ErrUsage.
func (c *Command) refuse() error {
	return cmp.Or(printTo(c.stderr, usage), ErrUsage)
}

// collect runs the collect command.
func (c *Command) collect(ctx context.Context, dir string, args []string) error {
	projects := c.projects
	var names []string
	flags := flag.NewFlagSet("collect", flag.ContinueOnError)
	flags.SetOutput(c.stderr)
	flags.Usage = func() {}
	flags.StringVar(&projects, "projects", projects, "")
	flags.Func("name", "", func(folder string) error {
		names = append(names, folder)

		return nil
	})
	err := flags.Parse(args)
	switch {
	case errors.Is(err, flag.ErrHelp):
		return printTo(c.stdout, usage)
	case err != nil || flags.NArg() > 0:
		return c.refuse()
	}

	projects = from(dir, projects)
	agents, err := transcript.Subagents(projects, review.IsReviewer)
	if err != nil {
		return fmt.Errorf("read the transcripts: %w", err)
	}
	if len(agents) == 0 {
		return fmt.Errorf("no review transcript found under %s", projects)
	}
	root := review.ProjectOf(dir)
	named := []string{root}
	for _, name := range names {
		named = append(named, review.ProjectOf(from(dir, name)))
	}
	got := review.Collect(agents, named, c.clock.Now())
	if len(got.Runs) == 0 {
		return fmt.Errorf("no review report can be read (%d tried)", len(got.Unreadable)+got.StillRunning)
	}
	spent, err := c.spent(ctx, projects, got.Projects, named)
	if err != nil {
		return err
	}
	for i, run := range got.Runs {
		got.Runs[i].USD = spent.Runs[run.ID]
	}
	if err := write(folderOf(root), got, spent); err != nil {
		return err
	}

	return printTo(c.stdout, counts(got))
}

// spent is what the sessions under projects used in the folders in counted,
// priced, with what the projects in named among them landed. A tracker that
// does not answer leaves that not known.
func (c *Command) spent(ctx context.Context, projects string, counted, named []string) (spend.Summary, error) {
	prices, err := spend.ReadPrices(c.prices)
	if err != nil {
		return spend.Summary{}, fmt.Errorf("price the spend: %w", err)
	}
	files, err := transcript.Files(projects)
	if err != nil {
		return spend.Summary{}, fmt.Errorf("read what was used: %w", err)
	}

	spent := spend.Summarize(files, counted, named, prices)
	c.landed(ctx, &spent)

	return spent, nil
}

// landed counts into spent the issues the named projects landed.
func (c *Command) landed(ctx context.Context, spent *spend.Summary) {
	since := spent.Since()
	if since.IsZero() {
		return
	}
	for _, folder := range spent.NamedProjects {
		issues, err := c.tracker.Closed(ctx, folder, since, c.clock.Now())
		if err != nil {
			// The report is committed: it names the project by its name alone.
			spent.NotKnown = fmt.Sprintf("%s in %s", err, filepath.Base(folder))

			return
		}
		spent.Count(issues)
	}
}

// from is path as read from the folder dir.
func from(dir, path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}

	return filepath.Join(dir, path)
}

// folderOf is where the command keeps its files of the project at root.
func folderOf(root string) string {
	return filepath.Join(root, "tmp", "review-retro")
}

// collected is what reviews.json holds.
type collected struct {
	Counts review.Counts `json:"counts"`
	Spend  spend.Summary `json:"spend"`
	Runs   []review.Run  `json:"runs"`
}

// write writes what was got to reviews.json in folder, and the batches to
// sort beside it. It tells git to leave folder alone first: the files hold
// other projects' text.
func write(folder string, got review.Collection, spent spend.Summary) error {
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return fmt.Errorf("make the folder of the runs: %w", err)
	}
	if err := writeFile(filepath.Join(folder, ".gitignore"), []byte("*\n")); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(folder, "reviews.json"), collected{got.Counts(), spent, got.Runs}); err != nil {
		return err
	}

	return writeBatches(folder, sorting.Batches(got.Runs))
}

// writeBatches writes batches to folder, in place of those there.
func writeBatches(folder string, batches []sorting.Batch) error {
	old, err := fs.Glob(os.DirFS(folder), "batch-*.json")
	if err != nil {
		return fmt.Errorf("list the batches of before: %w", err)
	}
	for _, name := range old {
		if err := os.Remove(filepath.Join(folder, name)); err != nil {
			return fmt.Errorf("remove a batch of before: %w", err)
		}
	}
	for i, batch := range batches {
		if err := writeJSON(filepath.Join(folder, batchName(i)), batch); err != nil {
			return err
		}
	}

	return nil
}

// batchName is the name of the file of the batch at index i.
func batchName(i int) string {
	return fmt.Sprintf("batch-%03d.json", i+1)
}

// encode is v as the files hold it, the same each time.
func encode(v any) ([]byte, error) {
	data, err := json.Marshal(v, jsontext.WithIndent("  "), json.Deterministic(true))
	if err != nil {
		return nil, fmt.Errorf("encode as JSON: %w", err)
	}

	return append(data, '\n'), nil
}

// writeJSON writes v as JSON to the file at name, for its owner alone.
func writeJSON(name string, v any) error {
	data, err := encode(v)
	if err != nil {
		return err
	}

	return writeFile(name, data)
}

// writeFile writes data to the file at name, for its owner alone.
func writeFile(name string, data []byte) error {
	if err := os.WriteFile(name, data, 0o600); err != nil {
		return fmt.Errorf("write a file: %w", err)
	}

	return nil
}

// counts is what collect prints about got.
func counts(got review.Collection) string {
	var text strings.Builder
	fmt.Fprintf(&text, "reviews: %d\nfix rounds: %d\nleft out, headless: %d\nleft out, no transcript: %d\n",
		got.Reviews, got.FixRounds, got.Headless, got.NoTranscript)
	fmt.Fprintf(&text, "unreadable: %d\n", len(got.Unreadable))
	for _, path := range got.Unreadable {
		fmt.Fprintf(&text, "  %s\n", path)
	}
	fmt.Fprintf(&text, "still running: %d\n", got.StillRunning)

	return text.String()
}

func printTo(w io.Writer, text string) error {
	if _, err := io.WriteString(w, text); err != nil {
		return fmt.Errorf("print: %w", err)
	}

	return nil
}

// Exit returns the code bs-review-retro exits with after Run returned err, and
// what it then says on stderr: 0 with no error, 2 for ErrUsage, both with
// nothing more to say, and else 1 with err.
func Exit(err error) (code int, says string) {
	switch {
	case errors.Is(err, ErrUsage):
		return 2, ""
	case err != nil:
		return 1, "bs-review-retro: " + err.Error() + "\n"
	}

	return 0, ""
}
