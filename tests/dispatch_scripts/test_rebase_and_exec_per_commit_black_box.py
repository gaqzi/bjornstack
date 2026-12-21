"""The real rebase-and-exec-per-commit script, run as a subprocess against real git.

Only the two cases that need git's own exec environment (the GIT_DIR git sets
for a `git rebase --exec` child) are black-box here; the failing-command
report is a case of the fake-git tests. Each case is a linked worktree on S,
two commits above main, clean.
"""

import subprocess

import pytest

from dispatch_scripts.git_driver import ENV, RealGit
from dispatch_scripts.repos import linked_worktree
from dispatch_scripts.script_shim import REBASE_SCRIPT

pytestmark = pytest.mark.slow


def run_script(worktree, command):
    return subprocess.run(
        [str(REBASE_SCRIPT), "main", command],
        cwd=worktree,
        env=ENV,
        capture_output=True,
        text=True,
        check=False,
    )


def test_a_git_init_run_by_the_command_leaves_the_main_repos_config_alone(base):
    git = RealGit(base)
    worktree = linked_worktree(git, base)
    elsewhere = base / "elsewhere"

    done = run_script(worktree, "git init -q %s" % elsewhere)

    assert (done.returncode, git.must(base / "repo", "config", "core.bare")) == (
        0,
        "false",
    ), done.stderr


def test_the_command_sees_the_worktree_through_its_cwd_and_none_of_the_location_variables(
    base,
):
    git = RealGit(base)
    worktree = linked_worktree(git, base)

    done = run_script(
        worktree,
        "git rev-parse --show-toplevel > out; env | grep -c '^GIT_DIR=' >> out || true",
    )

    assert (done.returncode, (worktree / "out").read_text()) == (
        0,
        "%s\n0\n" % worktree,
    ), done.stderr
