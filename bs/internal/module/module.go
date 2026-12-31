// Package module finds the Go module bs-mutate is to check, and says what is
// missing when it cannot.
package module

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// Find returns the folder of the Go module that holds dir, which is absolute:
// the nearest one with a go.mod, at or above dir in its git repository,
// without symbolic links. It fails when there is none to check, saying what
// is missing: a repository, a commit, a module or go, in that order. When git
// refuses a repository that is there, its error is what git said.
func Find(ctx context.Context, dir string) (string, error) {
	dir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", fmt.Errorf("find the folder: %w", err)
	}
	top, err := git(ctx, dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", noWorkFolder(err)
	}
	if _, err := git(ctx, dir, "rev-parse", "--verify", "--quiet", "HEAD^{commit}"); err != nil {
		return "", refused(err, "no commit named HEAD")
	}
	top = strings.TrimSuffix(top, "\n")
	for folder := dir; ; folder = filepath.Dir(folder) {
		if exists(filepath.Join(folder, "go.mod")) {
			return withGo(folder)
		}
		if folder == top {
			break
		}
	}
	below, err := modulesBelow(ctx, dir)
	if err != nil {
		return "", err
	}

	return "", &noModuleError{below: below}
}

// withGo returns module when there is a go on PATH to check it with.
func withGo(module string) (string, error) {
	if _, err := exec.LookPath("go"); err != nil {
		return "", errors.New("no go on PATH; run it in the project's dev shell")
	}

	return module, nil
}

// noModuleError says that no module holds the folder. What bs-mutate prints
// then ends with a period, also when no module follows.
type noModuleError struct {
	below []string
}

func (e *noModuleError) Error() string {
	says := "no Go module holds this folder."
	if len(e.below) > 0 {
		says += " Modules below it: " + strings.Join(e.below, ", ")
	}

	return says
}

// modulesBelow returns the folders below dir with a go.mod that git does not
// ignore, from dir and sorted.
func modulesBelow(ctx context.Context, dir string) ([]string, error) {
	out, err := git(ctx, dir, "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", ":(glob)**/go.mod")
	if err != nil {
		return nil, fmt.Errorf("list the modules below %s: %w", dir, err)
	}
	var folders []string
	for name := range strings.SplitSeq(out, "\x00") {
		// git also lists a file that was deleted and is still tracked.
		if name != "" && exists(filepath.Join(dir, name)) {
			folders = append(folders, path.Dir(name))
		}
	}
	slices.Sort(folders)

	return folders, nil
}

func exists(name string) bool {
	_, err := os.Stat(name)

	return err == nil
}

// refused is the error for a git command that failed with err: missing when
// git ran and refused, and err when it could not run.
func refused(err error, missing string) error {
	if _, ran := errors.AsType[*exec.ExitError](err); ran {
		return errors.New(missing)
	}

	return fmt.Errorf("ask git about the repository: %w", err)
}

// noWorkFolder is the error for git not naming a work folder, with err: that
// there is no repository when git found none, what git said when it refused
// for another reason, and err when it could not run.
func noWorkFolder(err error) error {
	exit, ran := errors.AsType[*exec.ExitError](err)
	if !ran {
		return fmt.Errorf("ask git about the repository: %w", err)
	}
	said := strings.TrimSpace(string(exit.Stderr))
	if strings.HasPrefix(said, "fatal: not a git repository (or any") {
		return errors.New("not in a git repository")
	}

	return errors.New(cmp.Or(said, "git rev-parse: "+err.Error()))
}

// git runs git in dir and returns what it printed.
func git(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	// Its words say whether there is a repository, so they are to be English.
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	out, err := cmd.Output()

	return string(out), err
}
