// Package tracker asks bd, the issue tracker, what it holds.
package tracker

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// Issue is a closed issue.
type Issue struct {
	ID          string    `json:"id"`
	ClosedAt    time.Time `json:"closed_at"`
	CloseReason string    `json:"close_reason"`
}

// Landed says whether the issue was closed as landed.
func (i Issue) Landed() bool {
	reason := strings.ToLower(i.CloseReason)

	return strings.HasPrefix(reason, "landed on main") || strings.HasPrefix(reason, "on main")
}

// BD runs bd.
type BD struct {
	program string
}

// New returns a BD that runs program, a name on PATH or a path.
func New(program string) BD {
	return BD{program: program}
}

// ownWords matches what the errors of Closed say, and nothing else.
var ownWords = regexp.MustCompile(`^(the project's folder is gone|bd is missing|bd did not start|` +
	`bd printed no list of issues|bd failed: exit status [0-9]+|bd was stopped by a signal)$`)

// OwnWords says whether text is what an error of Closed says, so that text read
// back from a file can be shown as that error was.
func OwnWords(text string) bool {
	return ownWords.MatchString(text)
}

// Closed returns the issues closed from from to to in the tracker of the
// project in folder, epics and decisions left out. Its errors hold nothing bd
// said, so that they can be shown to all.
func (b BD) Closed(ctx context.Context, folder string, from, to time.Time) ([]Issue, error) {
	cmd := exec.CommandContext(ctx, b.program, "list", "--status", "closed", "--exclude-type", "epic,decision",
		"--closed-after", from.UTC().Format(time.RFC3339), "--closed-before", to.UTC().Format(time.RFC3339),
		"--brief", "--json", "-n", "0")
	cmd.Dir = folder
	// A folder that is not there fails the start as a missing bd does.
	if _, err := os.Stat(folder); errors.Is(err, fs.ErrNotExist) {
		return nil, errors.New("the project's folder is gone")
	}
	out, err := cmd.Output()
	exit, ended := errors.AsType[*exec.ExitError](err)
	switch {
	case ended && !exit.Exited():
		// Not the system's name for the signal: OwnWords could not tell one
		// from any other words.
		return nil, errors.New("bd was stopped by a signal")
	case ended:
		return nil, fmt.Errorf("bd failed: %w", exit)
	case errors.Is(err, exec.ErrNotFound), errors.Is(err, fs.ErrNotExist):
		return nil, errors.New("bd is missing")
	case err != nil:
		// What the system says of it names paths of this machine.
		return nil, errors.New("bd did not start")
	}
	var issues []Issue
	if err := json.Unmarshal(out, &issues); err != nil {
		return nil, errors.New("bd printed no list of issues")
	}

	return issues, nil
}
