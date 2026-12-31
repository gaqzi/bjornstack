package reportbranch_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/reportbranch"
	"github.com/gaqzi/bjornstack/bs/internal/testsetup"
)

// project is a repository with a commit on main.
func project(t *testing.T) *testsetup.Repo {
	t.Helper()
	repo := testsetup.NewRepo(t)
	repo.Write("README", "")
	repo.Commit()
	repo.Git("branch", "--move", "--force", "main")

	return repo
}

// commitOn commits the file on a new branch, and goes back to main.
func commitOn(repo *testsetup.Repo, branch, file string) {
	repo.Git("checkout", "--quiet", "-b", branch)
	repo.Write(file, "x")
	repo.Commit()
	repo.Git("checkout", "--quiet", "main")
}

func TestOpen_makes_a_worktree_on_a_branch_for_the_report(t *testing.T) {
	repo := project(t)

	got, err := reportbranch.Open(t.Context(), repo.Path("."), "2026-03-02")

	require.NoError(t, err)
	require.Equal(t, reportbranch.Place{
		Name: "2026-03-02", Branch: "review-findings-2026-03-02",
		Worktree: repo.Path(".claude/worktrees/review-findings-2026-03-02"),
	}, got, "expected where the report goes")
	require.FileExists(t, repo.Path(".claude/worktrees/review-findings-2026-03-02/README"), "expected main's files")
	require.Equal(t, "main\n", repo.Git("branch", "--show-current"), "expected the main checkout left alone")
}

func TestOpen_takes_the_first_name_no_committed_report_has(t *testing.T) {
	cases := []struct {
		name, branch, file, want string
	}{
		{
			name: "passes one on main", branch: "other", file: "docs/review-findings/2026-03-02.md",
			want: "2026-03-02",
		},
		{
			name: "passes one on a branch not landed", branch: "review-findings-2026-03-02",
			file: "docs/review-findings/2026-03-02.json", want: "2026-03-02-2",
		},
		{
			name: "takes again one whose branch holds no report", branch: "review-findings-2026-03-02",
			file: "notes", want: "2026-03-02",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := project(t)
			commitOn(repo, c.branch, c.file)

			got, err := reportbranch.Open(t.Context(), repo.Path("."), "2026-03-02")

			require.NoError(t, err)
			require.Equal(t, c.want, got.Name, "expected the name")
		})
	}
}

func TestOpen_counts_on_from_the_reports_of_the_day_on_main(t *testing.T) {
	repo := project(t)
	repo.Write("docs/review-findings/2026-03-02.md", "x")
	repo.Write("docs/review-findings/2026-03-02-2.md", "x")
	repo.Commit()

	got, err := reportbranch.Open(t.Context(), repo.Path("."), "2026-03-02")

	require.NoError(t, err)
	require.Equal(t, "2026-03-02-3", got.Name, "expected the third name")
}

func TestOpen_uses_again_what_a_failed_run_left(t *testing.T) {
	cases := []struct {
		name   string
		remove []string
	}{
		{name: "writes in its worktree"},
		{
			name:   "makes a worktree again for its branch",
			remove: []string{"worktree", "remove", ".claude/worktrees/review-findings-2026-03-02"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := project(t)
			first, err := reportbranch.Open(t.Context(), repo.Path("."), "2026-03-02")
			require.NoError(t, err, "setup: open it once")
			gitIf(repo, c.remove)

			got, err := reportbranch.Open(t.Context(), repo.Path("."), "2026-03-02")

			require.NoError(t, err)
			require.Equal(t, first, got, "expected the same place")
			require.DirExists(t, got.Worktree, "expected the worktree")
		})
	}
}

// gitIf runs git with args, if any.
func gitIf(repo *testsetup.Repo, args []string) {
	if len(args) > 0 {
		repo.Git(args...)
	}
}

func TestOpen_says_what_git_said_when_it_refuses(t *testing.T) {
	_, err := reportbranch.Open(t.Context(), t.TempDir(), "2026-03-02")

	require.ErrorContains(t, err, "not a git repository", "expected git's words")
}
