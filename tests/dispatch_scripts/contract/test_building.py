"""The git calls that build a repo, run against the fake and against real git.

The first case is the invariant: a bare `git init` is a silent success, which
is the default Observation. Every other case shows only what differs.
"""

import pytest

from dispatch_scripts.git_driver import observation
from dispatch_scripts.repos import (
    commit_file,
    probe_repo,
    unrelated_history,
    working_tree,
)


def test_init_with_a_branch_name_succeeds_silently(git, base):
    root = base / "repo"
    root.mkdir()

    assert git.run(root, "init", "-q", "-b", "main") == observation()


def test_init_makes_the_git_dir_with_a_hooks_dir(git, base):
    root = base / "repo"
    root.mkdir()
    git.run(root, "init", "-q", "-b", "main")

    assert ((root / ".git").is_dir(), (root / ".git" / "hooks").is_dir()) == (
        True,
        True,
    )


def test_add_of_a_file_succeeds_silently(git, base):
    root = base / "repo"
    root.mkdir()
    git.run(root, "init", "-q", "-b", "main")
    (root / "a.txt").write_text("line\n")

    assert git.run(root, "add", "a.txt") == observation()


def test_quiet_commit_succeeds_silently(git, base):
    root = base / "repo"
    root.mkdir()
    git.run(root, "init", "-q", "-b", "main")
    (root / "a.txt").write_text("line\n")
    git.run(root, "add", "a.txt")

    assert git.run(root, "commit", "-q", "-m", "base") == observation()


def test_commit_with_nothing_staged_exits_1_and_says_so_on_stdout(git, base):
    root = probe_repo(git, base)

    assert git.run(root, "commit", "-q", "-m", "again") == observation(
        exit_code=1, stdout="On branch S\nnothing to commit, working tree clean\n"
    )


def test_add_of_a_missing_file_exits_128(git, base):
    root = probe_repo(git, base)

    assert git.run(root, "add", "nosuch.txt") == observation(
        exit_code=128, stderr="fatal: pathspec 'nosuch.txt' did not match any files\n"
    )


def test_checkout_of_a_missing_branch_exits_1(git, base):
    root = probe_repo(git, base)

    assert git.run(root, "checkout", "-q", "nosuch") == observation(
        exit_code=1,
        stderr="error: pathspec 'nosuch' did not match any file(s) known to git\n",
    )


def test_commit_in_a_repo_with_no_commit_yet_is_a_root_commit(git, base):
    root = base / "repo"
    root.mkdir()
    git.run(root, "init", "-q", "-b", "main")
    commit_file(git, root, "a.txt", "line\n", "base")

    assert git.run(root, "log", "--format=%s") == observation(stdout="base\n")


def test_log_in_a_branch_with_no_commit_yet_exits_128(git, base):
    root = probe_repo(git, base)
    git.run(root, "checkout", "-q", "--orphan", "unrelated")

    assert git.run(root, "log", "--format=%s") == observation(
        exit_code=128,
        stderr="fatal: your current branch 'unrelated' does not have any commits yet\n",
    )


@pytest.mark.parametrize(
    "setup,argv,expected",
    [
        pytest.param(
            lambda git, root: None,
            ["checkout", "-q", "main"],
            {"a.txt": "line\n", "lib.txt": "old\n"},
            id="checkout of main drops the files S added and restores the ones it changed",
        ),
        pytest.param(
            lambda git, root: None,
            ["reset", "-q", "--hard", "main"],
            {"a.txt": "line\n", "lib.txt": "old\n"},
            id="reset --hard to main does the same to the branch it stays on",
        ),
        pytest.param(
            lambda git, root: (root / "lib.txt").write_text("edited\n"),
            ["reset", "-q", "--hard"],
            {"a.txt": "line changed by a\n", "b.txt": "b\n", "lib.txt": "old\n"},
            id="reset --hard discards an uncommitted edit",
        ),
        pytest.param(
            lambda git, root: None,
            ["checkout", "-q", "--detach", "S"],
            {"a.txt": "line changed by a\n", "b.txt": "b\n", "lib.txt": "old\n"},
            id="checkout --detach of the branch it is on leaves the files",
        ),
        pytest.param(
            lambda git, root: git.must(root, "checkout", "-q", "--orphan", "unrelated"),
            ["rm", "-q", "-rf", "."],
            {},
            id="rm -rf . on an orphan branch empties the working tree",
        ),
    ],
)
def test_calls_that_move_the_working_tree_leave_exactly_these_files(
    git, base, setup, argv, expected
):
    root = probe_repo(git, base)
    setup(git, root)
    git.run(root, *argv)

    assert working_tree(root) == expected


def test_checkout_orphan_leaves_the_files_and_the_index_of_the_branch_it_left(
    git, base
):
    root = probe_repo(git, base)
    git.run(root, "checkout", "-q", "--orphan", "unrelated")

    assert git.run(
        root, "status", "--porcelain", "--untracked-files=no"
    ) == observation(stdout="A  a.txt\nA  b.txt\nA  lib.txt\n")


def test_a_commit_on_an_orphan_branch_has_no_parent_in_common_with_the_old_branch(
    git, base
):
    root = probe_repo(git, base)
    unrelated_history(git, root)

    assert git.run(root, "log", "--format=%s", "unrelated") == observation(stdout="X\n")


def test_worktree_add_makes_a_linked_worktree_whose_git_is_a_file_naming_its_admin_dir(
    git, base
):
    root = probe_repo(git, base)
    git.run(root, "checkout", "-q", "main")
    git.run(root, "worktree", "add", "-q", str(base / "linked"), "S")

    assert git.normalise((base / "linked" / ".git").read_text()) == (
        "gitdir: <tmp>/repo/.git/worktrees/linked\n"
    )


def test_worktree_add_checks_out_the_branch_in_the_new_worktree(git, base):
    root = probe_repo(git, base)
    git.run(root, "checkout", "-q", "main")
    git.run(root, "worktree", "add", "-q", str(base / "linked"), "S")

    assert working_tree(base / "linked") == {
        "a.txt": "line changed by a\n",
        "b.txt": "b\n",
        "lib.txt": "old\n",
    }
