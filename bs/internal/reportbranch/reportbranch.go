// Package reportbranch gives a report its name, and the branch and worktree it
// is committed in, so that the main checkout is not touched.
package reportbranch

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

// Folder is where the reports are, from the project's root.
const Folder = "docs/review-findings"

const (
	mainBranch = "main"
	prefix     = "review-findings-"
)

// Place is where a report goes.
type Place struct {
	Name, Branch, Worktree string
}

// Open returns the place of a report of date in the project at root: its name
// is the first of date, date-2 and so on that no report committed on main or
// on a report's branch has. The branch is made from main and checked out in a
// worktree under root's .claude/worktrees; both are used again when they are
// there with no committed report.
func Open(ctx context.Context, root, date string) (Place, error) {
	branches, err := git(ctx, root, "for-each-ref", "--format=%(refname:short)",
		"refs/heads/"+mainBranch, "refs/heads/"+prefix+"*")
	if err != nil {
		return Place{}, fmt.Errorf("list the branches: %w", err)
	}
	taken, exists := map[string]bool{}, map[string]bool{}
	for branch := range strings.FieldsSeq(branches) {
		exists[branch] = true
		files, err := git(ctx, root, "ls-tree", "--name-only", "refs/heads/"+branch, "--", Folder+"/")
		if err != nil {
			return Place{}, fmt.Errorf("list the reports on %s: %w", branch, err)
		}
		for file := range strings.Lines(files) {
			file = path.Base(strings.TrimSpace(file))
			taken[strings.TrimSuffix(file, path.Ext(file))] = true
		}
	}
	name := date
	for n := 2; taken[name]; n++ {
		name = date + "-" + strconv.Itoa(n)
	}
	place := Place{
		Name: name, Branch: prefix + name,
		Worktree: filepath.Join(root, ".claude", "worktrees", prefix+name),
	}

	return place, place.checkOut(ctx, root, exists[place.Branch])
}

// checkOut makes the place's worktree of the project at root, unless it is
// there.
func (p Place) checkOut(ctx context.Context, root string, branchExists bool) error {
	if _, err := os.Stat(filepath.Join(p.Worktree, ".git")); err == nil {
		return nil
	}
	args := []string{"worktree", "add", "--quiet", "-b", p.Branch, p.Worktree, mainBranch}
	if branchExists {
		args = []string{"worktree", "add", "--quiet", p.Worktree, p.Branch}
	}
	if _, err := git(ctx, root, args...); err != nil {
		return fmt.Errorf("make the worktree of %s: %w", p.Branch, err)
	}

	return nil
}

// git runs git in dir and returns what it printed. Its error is what git said.
func git(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		return "", fmt.Errorf("git: %s", strings.TrimSpace(string(exit.Stderr)))
	}
	if err != nil {
		return "", fmt.Errorf("run git: %w", err)
	}

	return string(out), nil
}
