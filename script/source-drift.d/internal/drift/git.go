package drift

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// repoVariables are the variables that point git at a repository other than
// the one it is run in; git rebase --exec exports some of them.
var repoVariables = []string{
	"GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_COMMON_DIR", "GIT_CONFIG", "GIT_CONFIG_PARAMETERS",
	"GIT_CONFIG_COUNT", "GIT_DIR", "GIT_GRAFT_FILE", "GIT_IMPLICIT_WORK_TREE", "GIT_INDEX_FILE",
	"GIT_NAMESPACE", "GIT_NO_REPLACE_OBJECTS", "GIT_OBJECT_DIRECTORY", "GIT_PREFIX",
	"GIT_REPLACE_REF_BASE", "GIT_SHALLOW_FILE", "GIT_WORK_TREE",
}

// Git reads sources through git clones of them.
type Git struct {
	base string
	dir  string
	env  []string
}

// NewGit returns a Git that clones repositories below the base URL or path
// base into directories below dir, which the caller removes. It runs git in
// environ without the variables that name a repository.
func NewGit(base, dir string, environ []string) *Git {
	env := slices.DeleteFunc(slices.Clone(environ), func(entry string) bool {
		name, _, _ := strings.Cut(entry, "=")
		return slices.Contains(repoVariables, name)
	})
	return &Git{base: strings.TrimSuffix(base, "/"), dir: dir, env: env}
}

// Compare clones repo, as "host/name", and compares pin with its HEAD.
func (g *Git) Compare(ctx context.Context, repo, pin string) (Comparison, error) {
	_, name, _ := strings.Cut(repo, "/")
	clone, err := os.MkdirTemp(g.dir, "clone-")
	if err != nil {
		return nil, fmt.Errorf("make a directory to clone %s into: %w", repo, err)
	}
	address := g.base + "/" + name
	if _, err := g.run(ctx, g.dir, "clone", "--quiet", "--bare", "--", address, filepath.Base(clone)); err != nil {
		return nil, fmt.Errorf("clone %s: %w", address, err)
	}
	if _, err := g.run(ctx, clone, "rev-parse", "--verify", "--quiet", "--end-of-options", pin+"^{commit}"); err != nil {
		return nil, fmt.Errorf("find pin %s in %s: %w", pin, address, err)
	}
	return &gitComparison{git: g, clone: clone, pin: pin}, nil
}

func (g *Git) run(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.Env = g.env
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, oneLine(stderr.String()))
	}
	return stdout.String(), nil
}

type gitComparison struct {
	git        *Git
	clone, pin string
}

func (c *gitComparison) Change(ctx context.Context, path string) (Change, bool, error) {
	diff, err := c.git.run(ctx, c.clone,
		"diff", "--no-color", "--no-ext-diff", "--no-textconv", "--no-renames", c.pin, "HEAD", "--", path)
	if err != nil {
		return Change{}, false, fmt.Errorf("diff %s since %s: %w", path, c.pin, err)
	}
	if diff == "" {
		return Change{}, false, nil
	}
	header, _, _ := strings.Cut(diff, "\n@@")
	if strings.Contains(header, "\ndeleted file mode ") {
		return Change{Gone: true}, true, nil
	}
	return Change{Patch: diff}, true, nil
}

func (c *gitComparison) File(ctx context.Context, path string) (string, error) {
	content, err := c.git.run(ctx, c.clone, "show", c.pin+":"+path)
	if err != nil {
		return "", fmt.Errorf("show %s at %s: %w", path, c.pin, err)
	}
	return content, nil
}
