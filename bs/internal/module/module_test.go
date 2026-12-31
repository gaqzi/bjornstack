package module_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/module"
	"github.com/gaqzi/bjornstack/bs/internal/testsetup"
)

func TestFind_fails_outside_a_git_repository(t *testing.T) {
	dir, _, err := module.Find(t.Context(), t.TempDir(), "HEAD")

	require.ErrorContains(t, err, "not in a git repository", "expected to be told what is missing")
	require.Empty(t, dir, "expected no module")
}

func TestFind_passes_on_why_git_refuses_a_repository_that_is_there(t *testing.T) {
	cases := []struct {
		name, config, assumeOtherOwner, says string
	}{
		{name: "for a broken config", config: "[broken", assumeOtherOwner: "0", says: "fatal: bad config line"},
		{name: "for another's repository", config: "", assumeOtherOwner: "1", says: "fatal: detected dubious ownership"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := testsetup.NewRepo(t)
			repo.Write(".git/config", c.config)
			// git's own switch for its tests of the ownership check.
			t.Setenv("GIT_TEST_ASSUME_DIFFERENT_OWNER", c.assumeOtherOwner)

			_, _, err := module.Find(t.Context(), repo.Path("."), "HEAD")

			require.ErrorContains(t, err, c.says, "expected git's message")
			require.Regexp(t, "^fatal: ", err.Error(), "expected no words before git's")
		})
	}
}

// fakeGit puts on PATH a git that is this shell script, and no other program.
func fakeGit(t *testing.T, script string) {
	t.Helper()
	folder := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(folder, "git"), []byte("#!/bin/sh\n"+script), 0o700),
		"setup: write git")
	t.Setenv("PATH", folder)
}

func TestFind_reads_git_in_English_to_tell_that_there_is_no_repository(t *testing.T) {
	// A git that speaks another language unless asked for English.
	fakeGit(t, `if [ "$LC_ALL" = C ]; then
	echo 'fatal: not a git repository (or any of the parent directories): .git' >&2
else
	echo 'fatal: inget git-arkiv' >&2
fi
exit 128
`)
	t.Setenv("LC_ALL", "sv_SE.UTF-8")

	_, _, err := module.Find(t.Context(), t.TempDir(), "HEAD")

	require.ErrorContains(t, err, "not in a git repository", "expected to be told what is missing")
}

func TestFind_says_how_git_ended_when_it_refuses_without_a_word(t *testing.T) {
	fakeGit(t, "exit 3\n")

	_, _, err := module.Find(t.Context(), t.TempDir(), "HEAD")

	require.ErrorContains(t, err, "exit status 3")
}

func TestFind_fails_in_a_repository_with_no_commit(t *testing.T) {
	repo := testsetup.NewRepo(t)

	_, _, err := module.Find(t.Context(), repo.Path("."), "HEAD")

	require.ErrorContains(t, err, "no commit named HEAD", "expected to be told what is missing")
}

// committed is a repository with a commit of the files, all empty.
func committed(t *testing.T, files ...string) *testsetup.Repo {
	t.Helper()
	repo := testsetup.NewRepo(t)
	for _, name := range files {
		repo.Write(name, "")
	}
	repo.Git("add", "--all")
	repo.Git("commit", "--quiet", "--allow-empty", "--message", "setup")

	return repo
}

func TestFind_returns_the_commit_git_reads_the_ref_as(t *testing.T) {
	repo := committed(t, "go.mod")
	first := strings.TrimSpace(repo.Git("rev-parse", "HEAD"))
	repo.Git("tag", "--annotate", "--message", "a tag of its own", "start")
	repo.Git("commit", "--quiet", "--allow-empty", "--message", "second")
	second := strings.TrimSpace(repo.Git("rev-parse", "HEAD"))
	cases := []struct {
		name, ref, want string
	}{
		{name: "for HEAD", ref: "HEAD", want: second},
		{name: "for a commit before it", ref: "HEAD~1", want: first},
		{name: "for a short hash", ref: first[:12], want: first},
		{name: "for an annotated tag", ref: "start", want: first},
		{name: "for a search of the messages", ref: ":/setup", want: first},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, commit, err := module.Find(t.Context(), repo.Path("."), c.ref)

			require.NoError(t, err)
			require.Equal(t, c.want, commit, "expected the commit %s names", c.ref)
		})
	}
}

func TestFind_fails_for_a_ref_that_names_no_commit(t *testing.T) {
	repo := committed(t, "go.mod")
	cases := []struct {
		name, ref string
	}{
		{name: "when git does not know it", ref: "nosuchref"},
		{name: "when it names a file", ref: "HEAD:go.mod"},
		{name: "when git has an option of that name", ref: "--all"},
		{name: "when it leaves out what a commit holds", ref: "^HEAD"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, _, err := module.Find(t.Context(), repo.Path("."), c.ref)

			require.ErrorContains(t, err, "no commit named "+c.ref, "expected to be told of the ref")
		})
	}
}

func TestFind_returns_the_nearest_folder_with_a_go_mod(t *testing.T) {
	repo := committed(t, "svc/go.mod", "svc/calc/deep/file")
	cases := []struct {
		name, from, want string
	}{
		{name: "when it holds it itself", from: "svc", want: "svc"},
		{name: "from a folder below it", from: "svc/calc/deep", want: "svc"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir, _, err := module.Find(t.Context(), repo.Path(c.from), "HEAD")

			require.NoError(t, err)
			require.Equal(t, repo.Path(c.want), dir, "expected the module's root from %s", c.from)
		})
	}
}

func TestFind_names_the_modules_below_a_folder_in_none(t *testing.T) {
	repo := committed(t, "tools/drift/go.mod", "guards/go/go.mod", "a-b/go.mod", "a/go.mod", "gone/go.mod",
		"notgo.mod/file", "side/xgo.mod")
	require.NoError(t, os.Remove(repo.Path("gone/go.mod")), "setup: delete a go.mod")
	repo.Write("new/go.mod", "")
	repo.Write(".gitignore", "/ignored/\n")
	repo.Write("ignored/go.mod", "")
	cases := []struct {
		name, from, says string
	}{
		{
			name: "sorted, without those git ignores or that are deleted", from: ".",
			says: "no Go module holds this folder. Modules below it: a, a-b, guards/go, new, tools/drift",
		},
		{
			name: "from the current folder", from: "tools",
			says: "no Go module holds this folder. Modules below it: drift",
		},
		{name: "and none when there is none", from: "side", says: "no Go module holds this folder."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, _, err := module.Find(t.Context(), repo.Path(c.from), "HEAD")

			require.ErrorContains(t, err, c.says, "expected to be told where the modules are")
		})
	}
}

func TestFind_does_not_look_above_the_repository(t *testing.T) {
	repo := committed(t)
	repo.Write("../go.mod", "")

	_, _, err := module.Find(t.Context(), repo.Path("."), "HEAD")

	require.ErrorContains(t, err, "no Go module holds this folder.", "expected the go.mod above not to count")
}

func TestFind_ends_when_git_is_pointed_at_another_repository(t *testing.T) {
	other := committed(t)
	repo := committed(t)
	t.Setenv("GIT_DIR", other.Path(".git"))
	t.Setenv("GIT_WORK_TREE", other.Path("."))

	_, _, err := module.Find(t.Context(), repo.Path("."), "HEAD")

	require.ErrorContains(t, err, "no Go module holds this folder.", "expected the search to end at the root")
}

func TestFind_stops_at_the_repository_reached_through_a_link(t *testing.T) {
	repo := committed(t, "svc/go.mod")
	link := filepath.Join(t.TempDir(), "link")
	require.NoError(t, os.Symlink(repo.Path("svc"), link), "setup: link to the module")

	dir, _, err := module.Find(t.Context(), link, "HEAD")

	require.NoError(t, err)
	require.Equal(t, repo.Path("svc"), dir, "expected the module behind the link")
}

// onlyGit leaves on PATH git and nothing else.
func onlyGit(t *testing.T) {
	t.Helper()
	git, err := exec.LookPath("git")
	require.NoError(t, err, "setup: find git")
	folder := t.TempDir()
	require.NoError(t, os.Symlink(git, filepath.Join(folder, "git")), "setup: link to git")
	t.Setenv("PATH", folder)
}

func TestFind_asks_for_go_on_PATH_once_it_has_a_module(t *testing.T) {
	cases := []struct {
		name, file, says string
	}{
		{name: "in a module", file: "go.mod", says: "no go on PATH; run it in the project's dev shell"},
		{name: "but not before the module", file: "file", says: "no Go module holds this folder."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := committed(t, c.file)
			onlyGit(t)

			_, _, err := module.Find(t.Context(), repo.Path("."), "HEAD")

			require.ErrorContains(t, err, c.says, "expected to be told what is missing first")
		})
	}
}

func TestFind_says_so_when_there_is_no_git(t *testing.T) {
	repo := testsetup.NewRepo(t)
	t.Setenv("PATH", t.TempDir())

	_, _, err := module.Find(t.Context(), repo.Path("."), "HEAD")

	require.ErrorIs(t, err, exec.ErrNotFound)
}
