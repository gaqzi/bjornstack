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
	"slices"
	"strings"
	"time"

	"github.com/gaqzi/bjornstack/bs/internal/findings"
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
another project. A copy of reviews.json is kept under
~/.local/share/bs-review-retro/<date>/, for its owner alone; XDG_DATA_HOME
stands for ~/.local/share when that is an absolute path. With a last report
it counts only the reports and spend written after that one was collected,
and says Nothing new since <date> when there is no report.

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

// Archive is the folder bs-review-retro keeps what it collected in, under
// data, the user's XDG_DATA_HOME, when that is absolute, and else under
// .local/share of home.
func Archive(data, home string) string {
	if !filepath.IsAbs(data) {
		data = filepath.Join(home, ".local", "share")
	}

	return filepath.Join(data, "bs-review-retro")
}

// Command is bs-review-retro.
type Command struct {
	version, projects, archive string
	prices                     []byte
	tracker                    Tracker
	clock                      Clock
	zone                       *time.Location
	stdout, stderr             io.Writer
}

// New returns bs-review-retro as built from version, reading the transcripts
// under projects unless told otherwise, keeping all it collects under archive,
// pricing what was used by the table in prices, asking tracker what was landed,
// taking the time from clock, giving dates as they are in zone and printing to
// stdout and stderr.
func New(
	version, projects, archive string, prices []byte, tracker Tracker, clock Clock, zone *time.Location,
	stdout, stderr io.Writer,
) *Command {
	return &Command{
		version: version, projects: projects, archive: archive, prices: prices, tracker: tracker, clock: clock,
		zone: zone, stdout: stdout, stderr: stderr,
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
	// Taken before any transcript is read: what is written from here on is the
	// next collect's.
	began := c.clock.Now()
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
		folder := from(dir, name)
		if info, err := os.Stat(folder); err != nil || !info.IsDir() {
			return fmt.Errorf("no folder to name at %s", folder)
		}
		named = append(named, review.ProjectOf(folder))
	}
	got := review.Collect(agents, named, began)
	if len(got.Runs) == 0 {
		return fmt.Errorf("no review report can be read (%d tried)", len(got.Unreadable)+got.StillRunning)
	}
	unnamed := unnamedNames(got.Projects, named)
	last, err := lastReport(ctx, root)
	if err != nil {
		return err
	}
	if got = got.Between(last.Until, began); len(got.Runs) == 0 {
		return c.nothingNew(folderOf(root), last.Until)
	}
	spent, err := c.spent(ctx, projects, got.Projects, named, last, began)
	if err != nil {
		return err
	}
	for i, run := range got.Runs {
		got.Runs[i].USD = spent.Runs[run.ID]
	}
	keys := make([]string, 0, len(named))
	for _, project := range named {
		keys = append(keys, review.KeyOf(project))
	}
	all := collected{began, keys, unnamed, got.Counts(), spent, got.Runs}
	if err := c.keep(all); err != nil {
		return fmt.Errorf("keep what was collected: %w", err)
	}
	if err := write(folderOf(root), all); err != nil {
		return err
	}

	return printTo(c.stdout, counts(got))
}

// unnamedNames returns the folder names of the projects that are not among
// named, each once. A name a named project has too may be written, as that
// project's.
func unnamedNames(projects, named []string) sorting.Names {
	ours := map[string]bool{}
	for _, project := range named {
		ours[sorting.Spelled(filepath.Base(project))] = true
	}
	var names sorting.Names
	for _, project := range projects {
		// A run that does not say where it is has no name.
		if name := filepath.Base(project); project != "" && !ours[sorting.Spelled(name)] {
			names = append(names, name)
		}
	}
	slices.Sort(names)

	return slices.Compact(names)
}

// nothingNew says that no report was written after until, and removes the runs
// of before from folder, so that no report is made of them.
func (c *Command) nothingNew(folder string, until time.Time) error {
	if err := os.Remove(filepath.Join(folder, "reviews.json")); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove the runs of before: %w", err)
	}

	return printTo(c.stdout, "Nothing new since "+until.In(c.zone).Format(time.DateOnly)+"\n")
}

// spent is what the sessions under projects used in the folders in counted
// since the last report and up to until, priced, with what the projects in
// named among them landed, and with the last report's figures from before the
// scout. A tracker that does not answer leaves what was landed not known.
func (c *Command) spent(
	ctx context.Context, projects string, counted, named []string, last findings.Report, until time.Time,
) (spend.Summary, error) {
	prices, err := spend.ReadPrices(c.prices)
	if err != nil {
		return spend.Summary{}, fmt.Errorf("price the spend: %w", err)
	}
	files, err := transcript.Files(projects)
	if err != nil {
		return spend.Summary{}, fmt.Errorf("read what was used: %w", err)
	}

	spent := spend.Summarize(files, counted, named, prices,
		spend.Since(last.Until), spend.Until(until), spend.ScoutLandedAt(last.Spend.ScoutLanded))
	c.landed(ctx, &spent, until)
	spent.CarryBefore(last.Spend)

	return spent, nil
}

// landed counts into spent the issues the named projects landed up to until.
func (c *Command) landed(ctx context.Context, spent *spend.Summary, until time.Time) {
	since := spent.Since()
	if since.IsZero() {
		return
	}
	for _, folder := range spent.NamedProjects {
		issues, err := c.tracker.Closed(ctx, folder, since, until)
		if err != nil {
			// The report is committed: it names the project by its name alone.
			spent.Uncounted(err.Error(), filepath.Base(folder))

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
	// Until is when collect began.
	Until time.Time `json:"until"`
	// Named are the keys of the named projects, those with no run included.
	Named []string `json:"named_project_keys"`
	// Unnamed are the folder names of the other projects with a run.
	Unnamed sorting.Names `json:"unnamed_project_names"`
	Counts  review.Counts `json:"counts"`
	Spend   spend.Summary `json:"spend"`
	Runs    []review.Run  `json:"runs"`
}

// keep writes what was got to reviews.json in a folder of its own under the
// archive, for its owner alone. The folder is named by the day collect began,
// with -2, -3 and on when that one is taken.
func (c *Command) keep(got collected) error {
	if err := os.MkdirAll(c.archive, 0o700); err != nil {
		return fmt.Errorf("make the archive: %w", err)
	}
	// A home may be a repository, and these files hold other projects' text.
	if err := writeFile(filepath.Join(c.archive, ".gitignore"), []byte("*\n")); err != nil {
		return err
	}
	day := filepath.Join(c.archive, got.Until.In(c.zone).Format(time.DateOnly))
	folder := day
	for n := 2; ; n++ {
		err := os.Mkdir(folder, 0o700)
		if err == nil {
			break
		}
		if !errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("make a folder of the archive: %w", err)
		}
		folder = fmt.Sprintf("%s-%d", day, n)
	}

	return writeJSON(filepath.Join(folder, "reviews.json"), got)
}

// write writes what was got to reviews.json in folder, and the batches to
// sort beside it. It tells git to leave folder alone first: the files hold
// other projects' text.
func write(folder string, got collected) error {
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return fmt.Errorf("make the folder of the runs: %w", err)
	}
	if err := writeFile(filepath.Join(folder, ".gitignore"), []byte("*\n")); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(folder, "reviews.json"), got); err != nil {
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
