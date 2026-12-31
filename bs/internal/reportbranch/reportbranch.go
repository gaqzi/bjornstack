// Package reportbranch gives a report its name, and the branch and worktree it
// is committed in, so that the main checkout is not touched.
package reportbranch

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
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
	branches, err := committed(ctx, root)
	if err != nil {
		return Place{}, err
	}
	taken, exists := map[string]bool{}, map[string]bool{}
	for _, branch := range branches {
		exists[branch.name] = true
		for _, file := range branch.files {
			taken[strings.TrimSuffix(path.Base(file), path.Ext(file))] = true
		}
	}
	name := date
	for n := 2; taken[name]; n++ {
		name = date + "-" + strconv.Itoa(n)
	}
	place := At(root, name)

	return place, place.checkOut(ctx, root, exists[place.Branch])
}

// At returns the place of the report called name in the project at root.
func At(root, name string) Place {
	return Place{
		Name: name, Branch: prefix + name,
		Worktree: filepath.Join(root, ".claude", "worktrees", prefix+name),
	}
}

// reportData matches the data file of a report, with its date and its suffix.
var reportData = regexp.MustCompile(`^` + Folder + `/([0-9]{4}-[0-9]{2}-[0-9]{2})(?:-([0-9]+))?\.json$`)

// Last returns the data file of the last report committed on main or on a
// report's branch in the project at root, that of the latest date and then the
// highest suffix, and what it holds. The file is its path from the project's
// root, and is empty when there is no report.
func Last(ctx context.Context, root string) (file string, data []byte, err error) {
	branches, err := committed(ctx, root)
	if err != nil {
		return "", nil, err
	}
	var on, date, suffix string
	for _, branch := range branches {
		for _, found := range branch.files {
			parts := reportData.FindStringSubmatch(found)
			if parts == nil {
				continue
			}
			// Of two numbers the longer is higher, and no suffix is the first
			// of its date.
			later := cmp.Or(
				cmp.Compare(parts[1], date), cmp.Compare(len(parts[2]), len(suffix)), cmp.Compare(parts[2], suffix),
			)
			if later > 0 {
				file, on, date, suffix = found, branch.name, parts[1], parts[2]
			}
		}
	}
	if file == "" {
		return "", nil, nil
	}
	held, err := git(ctx, root, "show", "refs/heads/"+on+":"+file)
	if err != nil {
		return "", nil, fmt.Errorf("read %s on %s: %w", file, on, err)
	}

	return file, []byte(held), nil
}

// Committed says whether the report called name is committed on main or on a
// report's branch in the project at root.
func Committed(ctx context.Context, root, name string) (bool, error) {
	branches, err := committed(ctx, root)
	if err != nil {
		return false, err
	}

	return slices.ContainsFunc(branches, func(b branch) bool {
		return slices.Contains(b.files, Folder+"/"+name+".json")
	}), nil
}

// branch is a branch that reports are committed on, with the files of its
// folder of reports.
type branch struct {
	name  string
	files []string
}

// committed returns main and the reports' branches of the project at root,
// those of them that are there.
func committed(ctx context.Context, root string) ([]branch, error) {
	names, err := git(ctx, root, "for-each-ref", "--format=%(refname:short)",
		"refs/heads/"+mainBranch, "refs/heads/"+prefix+"*")
	if err != nil {
		return nil, fmt.Errorf("list the branches: %w", err)
	}
	var all []branch
	for name := range strings.FieldsSeq(names) {
		files, err := git(ctx, root, "ls-tree", "--name-only", "refs/heads/"+name, "--", Folder+"/")
		if err != nil {
			return nil, fmt.Errorf("list the reports on %s: %w", name, err)
		}
		all = append(all, branch{name: name, files: strings.Fields(files)})
	}

	return all, nil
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
