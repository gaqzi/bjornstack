// Package sandbox runs a command closed off from the machine, with
// bubblewrap: what it sees and what it is passed.
package sandbox

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
)

// Command is a command to run closed off. It writes its report to a file.
type Command struct {
	// Dir is the folder it runs in, which is in a git repository.
	Dir string
	// Args is the command and its arguments, for a report written to
	// report.
	Args func(report string) []string
	// Read are folders it can read, when they exist.
	Read []string
	// Keep are folders it can write to, which are made when missing and
	// keep what was written.
	Keep []string
	// Pass names variables to pass on when set, besides the few every
	// command gets.
	Pass []string
	// Env are variables to set, each NAME=value.
	Env []string
	// Stderr gets what the command writes on stderr, when set, and what
	// bubblewrap does.
	Stderr io.Writer
}

// CommandError says that a command was run closed off and failed.
type CommandError struct {
	Err error
}

func (e *CommandError) Error() string {
	return "run closed off: " + e.Err.Error()
}

// Unwrap returns how the command ended.
func (e *CommandError) Unwrap() error {
	return e.Err
}

// SetupError says that a command could not be closed off, so that it was not
// run.
type SetupError struct {
	// Message is what stopped it, in bubblewrap's words when it ran.
	Message string
}

func (e *SetupError) Error() string {
	return "cannot close off the tests: " + e.Message
}

// Sandbox runs commands closed off with the bubblewrap at its path.
type Sandbox struct {
	bwrap string
}

// New returns a Sandbox that runs the bubblewrap at bwrap.
func New(bwrap string) *Sandbox {
	return &Sandbox{bwrap: bwrap}
}

// Run runs cmd and returns its report. The repository that holds cmd.Dir is
// readable; what is written there is thrown away. It fails when cmd does,
// also when a report was written, and with a SetupError, running nothing,
// when the repository holds the home folder.
func (s *Sandbox) Run(ctx context.Context, cmd Command) (report []byte, err error) {
	// A link to the folder is not seen inside.
	dir, err := resolve(cmd.Dir)
	if err != nil {
		return nil, fmt.Errorf("find the folder %s: %w", cmd.Dir, err)
	}
	folders, err := repository(ctx, dir)
	if err != nil {
		return nil, err
	}
	home, err := homeFolder()
	if err != nil {
		return nil, err
	}
	for _, folder := range folders {
		if within(home, folder) {
			return nil, &SetupError{Message: "the repository folder " + folder + " is the home folder or above it"}
		}
	}
	run, err := os.MkdirTemp(outside(os.TempDir(), folders), "bs-mutate")
	if err != nil {
		return nil, fmt.Errorf("make the report's folder: %w", err)
	}
	defer func() {
		if removeErr := os.RemoveAll(run); removeErr != nil {
			report, err = nil, errors.Join(err, fmt.Errorf("remove the report's folder: %w", removeErr))
		}
	}()
	// Only out is seen inside.
	out := filepath.Join(run, "out")
	if err := os.Mkdir(out, 0o700); err != nil {
		return nil, fmt.Errorf("make the report's folder: %w", err)
	}
	output := filepath.Join(out, "report.json")
	madeFiles := madeUpFiles(os.Getuid(), os.Getgid())
	fileArgs, files, err := openFiles(run, madeFiles)
	defer func() {
		for _, file := range files {
			_ = file.Close()
		}
	}()
	if err != nil {
		return nil, err
	}

	args := []string{
		"--unshare-all",
		"--new-session",
		"--proc", "/proc",
		"--dev", "/dev",
		// First, as what is mounted after may lie under it.
		"--tmpfs", "/tmp",
	}
	args = append(args, fileArgs...)
	// /tmp, the home folder in it and /etc are above the made-up files.
	own := []string{"/proc", "/dev"}
	for _, file := range madeFiles {
		own = append(own, file.path)
	}
	path := pathFolders(os.Getenv("PATH"), home, own)
	args = append(args, mounts(slices.Concat([]string{"/nix/store", "/bin", "/usr", "/lib", "/lib64"}, path, cmd.Read))...)
	for _, folder := range folders {
		args = append(args, "--overlay-src", folder, "--tmp-overlay", folder)
	}
	args = append(args, "--bind", out, out)
	for _, folder := range cmd.Keep {
		if err := os.MkdirAll(folder, 0o750); err != nil {
			return nil, fmt.Errorf("make the folder %s: %w", folder, err)
		}
		args = append(args, "--bind", folder, folder)
	}
	env := environment(cmd.Pass, append([]string{"PATH=" + strings.Join(path, string(os.PathListSeparator))}, cmd.Env...))
	args = append(append(args, env...), "--chdir", dir, "--")
	if err := s.start(ctx, run, append(args, cmd.Args(output)...), files, cmd.Stderr); err != nil {
		return nil, err
	}
	report, err = os.ReadFile(output)
	if err != nil {
		return nil, fmt.Errorf("read the report: %w", err)
	}

	return report, nil
}

// start runs bwrap with args, which end in the command, files as its
// ExtraFiles and its stderr also written to out, when set. It keeps what bwrap
// says about the command in dir. It fails with a SetupError when the command
// was not run, and with a CommandError when it was and failed.
func (s *Sandbox) start(
	ctx context.Context, dir string, args []string, files []*os.File, out io.Writer,
) error {
	status := filepath.Join(dir, "status")
	statusFile, err := os.Create(status)
	if err != nil {
		return fmt.Errorf("make bubblewrap's status file: %w", err)
	}

	// --die-with-parent follows the thread that started bwrap, so this
	// goroutine keeps its thread until bwrap has ended.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ownArgs := []string{"--die-with-parent", "--json-status-fd", strconv.Itoa(3 + len(files))}
	bwrap := exec.CommandContext(ctx, s.bwrap, append(ownArgs, args...)...)
	// A command inside can read bubblewrap's own variables from /proc, so it
	// has none. nil would give it all of this process's.
	bwrap.Env = []string{}
	bwrap.ExtraFiles = append(slices.Clone(files), statusFile)
	var stderr strings.Builder
	bwrap.Stderr = io.MultiWriter(&stderr, cmp.Or(out, io.Discard))
	runErr := bwrap.Run()
	if err := statusFile.Close(); err != nil {
		return fmt.Errorf("close bubblewrap's status file: %w", errors.Join(err, runErr))
	}
	if runErr == nil {
		return nil
	}
	written, err := os.ReadFile(status)
	if err != nil {
		return fmt.Errorf("read bubblewrap's status file: %w", err)
	}
	// bwrap writes the exit code of a command it ran, and of no other.
	if !bytes.Contains(written, []byte(`"exit-code"`)) {
		return &SetupError{Message: cmp.Or(strings.TrimSpace(stderr.String()), runErr.Error())}
	}

	return &CommandError{Err: runErr}
}

// homeFolder returns the home folder of the user, without symbolic links when
// it is there.
func homeFolder() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find the home folder: %w", err)
	}
	if resolved, err := resolve(home); err == nil {
		return resolved, nil
	}

	return home, nil
}

// repository returns the work folder of the git repository that holds dir,
// and the folder git keeps the repository in, which for a linked worktree is
// outside it.
func repository(ctx context.Context, dir string) ([]string, error) {
	out, err := exec.CommandContext(ctx, "git", "-C", dir, "rev-parse", "--path-format=absolute",
		"--show-toplevel", "--git-common-dir").Output()
	if err != nil {
		return nil, fmt.Errorf("find the repository of %s: %w", dir, err)
	}

	return strings.Split(strings.TrimSuffix(string(out), "\n"), "\n"), nil
}
