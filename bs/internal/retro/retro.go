// Package retro is bs-review-retro's command line.
package retro

import (
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gaqzi/bjornstack/bs/internal/review"
	"github.com/gaqzi/bjornstack/bs/internal/transcript"
)

const usage = `usage: bs-review-retro [--version | --help]
       bs-review-retro collect [--projects <dir>] [--name <folder>]...

collect gathers what the reviewers reported in every session transcript
under <dir>, ~/.claude/projects when not given. It writes the runs to
tmp/review-retro/reviews.json in the project it is run in, and prints what
it read. That project and each folder given to --name are named there; any
other is called another project.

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

// Command is bs-review-retro.
type Command struct {
	version, projects string
	clock             Clock
	stdout, stderr    io.Writer
}

// New returns bs-review-retro as built from version, reading the transcripts
// under projects unless told otherwise, taking the time from clock and
// printing to stdout and stderr.
func New(version, projects string, clock Clock, stdout, stderr io.Writer) *Command {
	return &Command{version: version, projects: projects, clock: clock, stdout: stdout, stderr: stderr}
}

// Run runs bs-review-retro with args in the folder dir, which is absolute. It
// fails with ErrUsage for arguments it does not take, and writes nothing when
// it finds no review transcript or can read no report.
func (c *Command) Run(dir string, args []string) error {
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
		return c.collect(dir, args)
	}

	return c.refuse()
}

// refuse says how to run bs-review-retro and returns ErrUsage.
func (c *Command) refuse() error {
	return cmp.Or(printTo(c.stderr, usage), ErrUsage)
}

// collect runs the collect command.
func (c *Command) collect(dir string, args []string) error {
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
	if err := write(filepath.Join(root, "tmp", "review-retro"), got.Runs); err != nil {
		return err
	}

	return printTo(c.stdout, counts(got))
}

// from is path as read from the folder dir.
func from(dir, path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}

	return filepath.Join(dir, path)
}

// write writes runs to reviews.json in folder, which it tells git to leave
// alone first: the file holds other projects' text.
func write(folder string, runs []review.Run) error {
	data, err := json.Marshal(struct {
		Runs []review.Run `json:"runs"`
	}{runs}, jsontext.WithIndent("  "))
	if err != nil {
		return fmt.Errorf("encode the runs: %w", err)
	}
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return fmt.Errorf("make the folder of the runs: %w", err)
	}
	if err := os.WriteFile(filepath.Join(folder, ".gitignore"), []byte("*\n"), 0o600); err != nil {
		return fmt.Errorf("tell git to leave the runs alone: %w", err)
	}
	if err := os.WriteFile(filepath.Join(folder, "reviews.json"), append(data, '\n'), 0o600); err != nil {
		return fmt.Errorf("write the runs: %w", err)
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
