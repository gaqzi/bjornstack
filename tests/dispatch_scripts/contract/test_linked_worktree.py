"""The same calls in a linked worktree, where .git is a file and the admin dir lives under the main repo.

The default Outcome is the run where every exec passes, as in test_rebase.py.
"""

import os

import pytest

from dispatch_scripts.git_driver import observation
from dispatch_scripts.repos import (
    FAIL_WHERE_B_EXISTS,
    exec_failed_on_probe_b,
    linked_worktree,
    observed_after,
    outcome,
    rebase,
    rebase_started,
)

ADMIN = "<tmp>/repo/.git/worktrees/linked"


@pytest.mark.parametrize(
    "argv,expected",
    [
        pytest.param(
            ["rev-parse", "--git-path", "rebase-merge"],
            observation(stdout=ADMIN + "/rebase-merge\n"),
            id="rev-parse --git-path rebase-merge is absolute under the admin dir",
        ),
        pytest.param(
            ["rev-parse", "--git-path", "rebase-apply"],
            observation(stdout=ADMIN + "/rebase-apply\n"),
            id="rev-parse --git-path rebase-apply is absolute under the admin dir",
        ),
        pytest.param(
            ["rev-parse", "--absolute-git-dir"],
            observation(stdout=ADMIN + "\n"),
            id="rev-parse --absolute-git-dir is the admin dir",
        ),
        pytest.param(
            ["rev-parse", "--abbrev-ref", "HEAD"],
            observation(stdout="S\n"),
            id="rev-parse --abbrev-ref HEAD names the branch",
        ),
        pytest.param(
            ["symbolic-ref", "-q", "--short", "HEAD"],
            observation(stdout="S\n"),
            id="symbolic-ref on a branch",
        ),
        pytest.param(
            ["status", "--porcelain", "--untracked-files=no"],
            observation(),
            id="status of a clean tree is empty",
        ),
        pytest.param(
            ["rev-list", "--count", "main..HEAD"],
            observation(stdout="2\n"),
            id="rev-list --count of the commits on top of main",
        ),
        pytest.param(
            ["rebase", "--abort"],
            observation(exit_code=128, stderr="fatal: no rebase in progress\n"),
            id="rebase --abort with no rebase running exits 128",
        ),
    ],
)
def test_a_read_in_a_linked_worktree_answers_as_git_does(git, base, argv, expected):
    root = linked_worktree(git, base)

    assert git.run(root, *argv) == expected


def test_every_exec_passing_in_a_linked_worktree_leaves_the_branch_and_no_rebase_state(
    git, base
):
    root = linked_worktree(git, base)

    assert observed_after(git, root, *rebase("main", "true")) == outcome()


def test_an_exec_failing_in_a_linked_worktree_stops_with_its_state_in_the_admin_dir(
    git, base
):
    root = linked_worktree(git, base)

    assert observed_after(git, root, *rebase("main", FAIL_WHERE_B_EXISTS)) == outcome(
        exit_code=1,
        stdout="passed probe a\n",
        stderr="warning: execution failed: test ! -e b.txt\n",
        branch="HEAD",
        rebase_dir_exists=True,
        done=(
            "pick <sha> # probe a\n"
            "exec test ! -e b.txt\n"
            "exec git log -1 --format='passed %s'\n"
            "pick <sha> # probe b\n"
            "exec test ! -e b.txt\n"
        ),
    )


def test_a_rebase_while_one_is_in_progress_in_a_linked_worktree_exits_128(git, base):
    root = linked_worktree(git, base)
    rebase_started(git, root)

    assert observed_after(git, root, *rebase("main", "true")) == outcome(
        exit_code=128,
        stdout="",
        stderr="fatal: It seems that there is already a rebase-merge directory, and\n",
        branch="HEAD",
        subjects=("base", "base lib", "probe a"),
        rebase_dir_exists=True,
        done="pick <sha> # probe a\nexec false\n",
    )


def test_rebase_abort_in_a_linked_worktree_puts_the_branch_back(git, base):
    root = linked_worktree(git, base)
    rebase_started(git, root)

    assert observed_after(git, root, "rebase", "--abort") == outcome(
        stdout="", stderr=""
    )


@pytest.mark.skipif(os.geteuid() == 0, reason="chmod does not restrict root")
def test_a_rebase_where_git_cannot_create_its_state_prints_could_not_create_and_exits_0(
    git, base
):
    root = linked_worktree(git, base)
    admin_dir = base / "repo" / ".git" / "worktrees" / "linked"
    admin_dir.chmod(0o555)

    try:
        observed = observed_after(git, root, *rebase("main", "true"))
    finally:
        admin_dir.chmod(0o755)

    assert observed == outcome(
        exit_code=0,
        stdout="",
        stderr="error: could not create temporary "
        "<tmp>/repo/.git/worktrees/linked/rebase-merge: Permission denied\n",
    )


def test_rebase_abort_in_a_linked_worktree_after_an_exec_failed_puts_the_branch_back(
    git, base
):
    root = linked_worktree(git, base)
    exec_failed_on_probe_b(git, root)

    assert observed_after(git, root, "rebase", "--abort") == outcome(
        stdout="", stderr=""
    )
