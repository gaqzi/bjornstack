// Package testsetup holds the test helpers that more than one package of
// bjornstack's tools uses.
package testsetup

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Repo is a git repository in a temporary folder of its own.
type Repo struct {
	t    *testing.T
	root string
}

// NewRepo makes an empty git repository, removed when the test ends.
func NewRepo(t *testing.T) *Repo {
	t.Helper()
	r := &Repo{t: t, root: t.TempDir()}
	r.Git("init", "--quiet")

	return r
}

// Worktree adds a linked worktree of what is committed, in a temporary folder
// of its own.
func (r *Repo) Worktree() *Repo {
	r.t.Helper()
	root := filepath.Join(r.t.TempDir(), "linked")
	r.Git("worktree", "add", "--quiet", root)

	return &Repo{t: r.t, root: root}
}

// Path returns the absolute path of name, a slash-separated path from the
// repository's root.
func (r *Repo) Path(name string) string {
	return filepath.Join(r.root, filepath.FromSlash(name))
}

// Write puts content in the file name, making its folders.
func (r *Repo) Write(name, content string) {
	r.t.Helper()
	require.NoError(r.t, os.MkdirAll(filepath.Dir(r.Path(name)), 0o750), "setup: make the folder of %s", name)
	require.NoError(r.t, os.WriteFile(r.Path(name), []byte(content), 0o600), "setup: write %s", name)
}

// Commit commits everything in the work folder.
func (r *Repo) Commit() {
	r.t.Helper()
	r.Git("add", "--all")
	r.Git("commit", "--quiet", "--message", "setup")
}

// Git runs git in the repository's root and returns what it printed.
func (r *Repo) Git(args ...string) string {
	r.t.Helper()
	args = append([]string{
		"-c", "user.name=test", "-c", "user.email=test@localhost", "-c", "commit.gpgsign=false",
	}, args...)
	cmd := exec.CommandContext(r.t.Context(), "git", args...)
	cmd.Dir = r.root
	cmd.Env = Env(r.t)
	out, err := cmd.CombinedOutput()
	require.NoError(r.t, err, "setup: git %s: %s", strings.Join(args, " "), out)

	return string(out)
}

// Env returns the test's environment without the variables that point git
// at another repository, which a git hook or rebase --exec sets.
func Env(t *testing.T) []string {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), "git", "rev-parse", "--local-env-vars").Output()
	require.NoError(t, err, "setup: list git's repository variables")
	local := strings.Fields(string(out))

	return slices.DeleteFunc(os.Environ(), func(entry string) bool {
		name, _, _ := strings.Cut(entry, "=")

		return slices.Contains(local, name)
	})
}
