"""The real fast-forward script, run as a subprocess against real git from outside the checkout.

The two acceptance scenarios are black-box here (a merge at the recorded head
and a target that moved). The remaining cases are what only real git can
answer: the order of the checks, what counts as ahead, a merge git refuses,
every input refusal's wording and order, a relative checkout path and the usage
errors. The pure rules (argument shapes, the hash check, the summary line per
outcome) are in test_fast_forward_unit.py.
"""

import subprocess

import pytest

from dispatch_scripts.git_driver import ENV, RealGit
from dispatch_scripts.repos import (
    detached_checkout,
    dirty_file_story_rewrites,
    landing_repo,
    landing_unchanged,
    story_at_target,
    story_behind_target,
    target_moved,
)
from dispatch_scripts.script_shim import FAST_FORWARD_SCRIPT

pytestmark = pytest.mark.slow

USAGE = "usage: fast-forward <checkout> <branch> [--expect <head>]\n"
TIMEOUT = 60


def run_script(cwd, *argv):
    return subprocess.run(
        [str(FAST_FORWARD_SCRIPT), *argv],
        cwd=cwd,
        env=ENV,
        capture_output=True,
        text=True,
        check=False,
        timeout=TIMEOUT,
    )


def test_the_target_at_the_recorded_head_is_fast_forwarded(base):
    git = RealGit(base)
    landing = landing_repo(git, base)

    done = run_script(base, str(landing.root), "story", "--expect", landing.m)

    assert (
        done.returncode,
        done.stdout,
        git.must(landing.root, "rev-parse", "main"),
        git.must(landing.root, "rev-list", "--count", "main"),
        (landing.root / "a.txt").read_text(),
    ) == (
        0,
        "merged story into main at %s\n" % landing.s1,
        landing.s1,
        "2",
        "line changed by S1\n",
    ), done.stderr


def test_a_target_that_moved_is_kept_where_it_is(base):
    git = RealGit(base)
    landing = landing_repo(git, base)
    target_moved(git, landing)
    m2 = git.must(landing.root, "rev-parse", "main")

    done = run_script(base, str(landing.root), "story", "--expect", landing.m)

    assert (
        done.returncode,
        done.stdout,
        git.must(landing.root, "rev-parse", "main"),
    ) == (
        1,
        "kept main at %s: expected %s\n" % (m2, landing.m),
        m2,
    ), done.stderr


def test_a_commit_hash_is_merged_like_a_branch_name(base):
    git = RealGit(base)
    landing = landing_repo(git, base)

    done = run_script(base, str(landing.root), landing.s1, "--expect", landing.m)

    assert (
        done.returncode,
        done.stdout,
        git.must(landing.root, "rev-parse", "main"),
        git.must(landing.root, "rev-list", "--count", "main"),
        git.must(landing.root, "rev-list", "--merges", "--count", "main"),
    ) == (
        0,
        "merged %s into main at %s\n" % (landing.s1, landing.s1),
        landing.s1,
        "2",
        "0",
    ), done.stderr


def test_without_expect_the_merge_runs_from_the_targets_head(base):
    git = RealGit(base)
    landing = landing_repo(git, base)

    done = run_script(base, str(landing.root), "story")

    assert (done.returncode, done.stdout, git.must(landing.root, "rev-parse", "main")) == (
        0,
        "merged story into main at %s\n" % landing.s1,
        landing.s1,
    ), done.stderr


def test_a_branch_at_the_targets_head_changes_nothing(base):
    git = RealGit(base)
    landing = landing_repo(git, base)
    story_at_target(git, landing)

    done = run_script(base, str(landing.root), "story", "--expect", landing.m)

    assert (done.returncode, done.stdout, git.must(landing.root, "rev-parse", "main")) == (
        0,
        "main already at %s\n" % landing.m,
        landing.m,
    ), done.stderr


def test_the_expect_check_comes_before_the_already_at_check(base):
    git = RealGit(base)
    landing = landing_repo(git, base)
    story_at_target(git, landing)

    done = run_script(base, str(landing.root), "story", "--expect", landing.s1)

    assert (done.returncode, done.stdout) == (
        1,
        "kept main at %s: expected %s\n" % (landing.m, landing.s1),
    ), done.stderr


@pytest.mark.parametrize(
    "setup",
    [target_moved, story_behind_target],
    ids=["a branch that diverged from the target", "a branch the target already contains"],
)
def test_a_branch_that_is_not_ahead_is_kept_out(base, setup):
    git = RealGit(base)
    landing = landing_repo(git, base)
    setup(git, landing)
    head = git.must(landing.root, "rev-parse", "main")

    done = run_script(base, str(landing.root), "story")

    assert (done.returncode, done.stdout, git.must(landing.root, "rev-parse", "main")) == (
        1,
        "kept main at %s: story is not ahead of it\n" % head,
        head,
    ), done.stderr


def test_a_merge_git_refuses_exits_3_with_gits_message_and_leaves_the_target(base):
    git = RealGit(base)
    landing = landing_repo(git, base)
    dirty_file_story_rewrites(git, landing)

    done = run_script(base, str(landing.root), "story", "--expect", landing.m)

    assert (
        done.returncode,
        done.stdout,
        "overwritten" in done.stderr,
        git.must(landing.root, "rev-parse", "main"),
        (landing.root / "a.txt").read_text(),
    ) == (
        3,
        "kept main at %s: git refused the merge\n" % landing.m,
        True,
        landing.m,
        "edited\n",
    ), done.stderr


@pytest.mark.parametrize(
    "setup,args,stderr",
    [
        (
            landing_unchanged,
            ["story", "--expect", "abc123"],
            "--expect is not a commit hash\n",
        ),
        (landing_unchanged, ["nosuch"], "unknown branch nosuch\n"),
        (
            landing_unchanged,
            ["0123456789abcdef0123456789abcdef01234567"],
            "unknown branch 0123456789abcdef0123456789abcdef01234567\n",
        ),
        (
            detached_checkout,
            ["story"],
            "not on a branch (HEAD is detached)\n",
        ),
        (
            detached_checkout,
            ["nosuch", "--expect", "abc123"],
            "not on a branch (HEAD is detached)\n"
            "unknown branch nosuch\n"
            "--expect is not a commit hash\n",
        ),
    ],
    ids=[
        "an --expect that is no full hash",
        "a branch that does not exist",
        "a hash that is no commit",
        "a detached checkout",
        "every reason at once, one line each in the acceptance's order",
    ],
)
def test_input_is_refused_with_each_reason_on_stderr_and_nothing_written(
    base, setup, args, stderr
):
    git = RealGit(base)
    landing = landing_repo(git, base)
    setup(git, landing)
    head = git.must(landing.root, "rev-parse", "HEAD")

    done = run_script(base, str(landing.root), *args)

    assert (
        done.returncode,
        done.stdout,
        done.stderr,
        git.must(landing.root, "rev-parse", "HEAD"),
        git.must(landing.root, "rev-parse", "story"),
    ) == (2, "", stderr, head, landing.s1)


def test_a_directory_that_is_no_git_work_tree_is_refused_alone(base):
    git = RealGit(base)
    landing = landing_repo(git, base)
    plain = base / "plain"
    plain.mkdir()

    done = run_script(base, str(plain), "nosuch", "--expect", "abc123")

    assert (done.returncode, done.stdout, done.stderr) == (
        2,
        "",
        "not a git work tree: %s\n" % plain,
    )
    assert git.must(landing.root, "rev-parse", "main") == landing.m


@pytest.mark.parametrize(
    "extra",
    [
        [],
        ["only-one"],
        ["one", "two", "three"],
        ["one", "two", "-x"],
        ["one", "two", "--expect"],
    ],
    ids=[
        "no arguments",
        "one argument",
        "three arguments",
        "an unknown option",
        "--expect without its value",
    ],
)
def test_a_usage_error_is_reported_alone(base, extra):
    done = run_script(base, *extra)

    assert (done.returncode, done.stdout, done.stderr) == (2, "", USAGE)


def test_a_relative_checkout_resolves_against_the_callers_directory(base):
    git = RealGit(base)
    landing = landing_repo(git, base)

    done = run_script(base, "repo", "story", "--expect", landing.m)

    assert (done.returncode, done.stdout, git.must(landing.root, "rev-parse", "main")) == (
        0,
        "merged story into main at %s\n" % landing.s1,
        landing.s1,
    ), done.stderr
