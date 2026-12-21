"""The real squash-fixups script, run as a subprocess against real git from the main checkout.

The two acceptance scenarios are black-box here (a squash and a conflicting
squash that is undone). The remaining cases are what only real git can
answer: which commits count as fixups, which stops git reports with a commit
and which without, every refusal's wording and order, a relative worktree
path, and an interrupting signal while git is mid-rebase. The pure rules
(usage, fixup subjects, the summary line per exit code) are in
test_squash_fixups_unit.py.
"""

import os
import signal
import subprocess
import time

import pytest

from dispatch_scripts.git_driver import ENV, RealGit
from dispatch_scripts.repos import (
    PARSER_FIXUP,
    detached_feature,
    dirty_tracked_file_in_feature,
    failing_commit_hook,
    feature_unchanged,
    feature_with_fixups,
    rebase_started_in_feature,
    refusing_rebase_hook,
    slow_commit_hook,
    untracked_file_in_feature,
)
from dispatch_scripts.script_shim import SQUASH_SCRIPT

pytestmark = pytest.mark.slow

USAGE = "usage: squash-fixups <worktree> <base>\n"
CONFLICTING_LEXER = ("parser.txt", "lexer touched\n", "add lexer")
TIMEOUT = 60


def run_script(feature, *argv, cwd=None, env=ENV):
    return subprocess.run(
        [str(SQUASH_SCRIPT), *argv],
        cwd=cwd or feature.root,
        env=env,
        capture_output=True,
        text=True,
        check=False,
        timeout=TIMEOUT,
    )


def subjects_above(git, feature):
    return tuple(
        git.must(
            feature.root, "log", "--reverse", "--format=%s", feature.base + "..F"
        ).split("\n")
    )


def rebase_dir_exists(git, feature):
    return any(
        (feature.worktree / git.must(feature.worktree, "rev-parse", "--git-path", name)).exists()
        for name in ("rebase-merge", "rebase-apply")
    )


def test_fixups_are_folded_into_their_commits(base):
    git = RealGit(base)
    feature = feature_with_fixups(git, base)

    done = run_script(feature, str(feature.worktree), feature.base)

    assert (
        done.returncode,
        done.stdout,
        subjects_above(git, feature),
        git.must(feature.root, "show", "F~1:parser.txt"),
        git.must(feature.root, "show", "F:lexer.txt"),
    ) == (
        0,
        "squashed 1 fixups on F onto %s; head %s\n"
        % (feature.base, git.must(feature.root, "rev-parse", "F")),
        ("add parser", "add lexer"),
        "parser fixed",
        "lexer",
    ), done.stderr


def another_repository(git, base):
    other = base / "other"
    other.mkdir()
    git.must(other, "init", "-q", "-b", "elsewhere")
    git.must(other, "commit", "-q", "--allow-empty", "-m", "unrelated")
    return other


def test_a_git_dir_in_the_environment_does_not_point_the_script_at_another_repository(
    base,
):
    git = RealGit(base)
    feature = feature_with_fixups(git, base)
    other = another_repository(git, base)
    pointed_elsewhere = {**ENV, "GIT_DIR": str(other / ".git")}

    done = run_script(
        feature, str(feature.worktree), feature.base, env=pointed_elsewhere
    )

    assert (done.returncode, done.stdout, subjects_above(git, feature)) == (
        0,
        "squashed 1 fixups on F onto %s; head %s\n"
        % (feature.base, git.must(feature.root, "rev-parse", "F")),
        ("add parser", "add lexer"),
    ), done.stderr


def test_a_conflicting_squash_is_undone(base):
    git = RealGit(base)
    feature = feature_with_fixups(git, base, lexer=CONFLICTING_LEXER)

    done = run_script(feature, str(feature.worktree), feature.base)

    assert (
        done.returncode,
        done.stdout,
        git.must(feature.root, "rev-parse", "F"),
        git.must(feature.worktree, "rev-parse", "--abbrev-ref", "HEAD"),
        rebase_dir_exists(git, feature),
        git.must(feature.worktree, "status", "--porcelain"),
    ) == (
        3,
        "stopped on 'fixup! add parser' (conflict or other failure); F kept at %s\n"
        % feature.head,
        feature.head,
        "F",
        False,
        "",
    ), done.stderr


def test_a_branch_with_no_fixups_is_left_as_it_is(base):
    git = RealGit(base)
    feature = feature_with_fixups(git, base, fixups=())

    done = run_script(feature, str(feature.worktree), feature.base)

    assert (done.returncode, done.stdout, git.must(feature.root, "rev-parse", "F")) == (
        0,
        "no fixups on F; head %s\n" % feature.head,
        feature.head,
    ), done.stderr


def test_a_fixup_whose_target_is_not_on_the_branch_is_counted_as_left(base):
    git = RealGit(base)
    feature = feature_with_fixups(
        git, base, fixups=(("old.txt", "old\n", "fixup! something old"),)
    )

    done = run_script(feature, str(feature.worktree), feature.base)

    assert (
        done.returncode,
        done.stdout,
        subjects_above(git, feature),
    ) == (
        0,
        "squashed 0 fixups on F onto %s; head %s; 1 fixup! commits left\n"
        % (feature.base, git.must(feature.root, "rev-parse", "F")),
        ("add parser", "add lexer", "fixup! something old"),
    ), done.stderr


SQUASH = ("parser.txt", "parser squashed\n", "squash! add parser")
AMEND = ("parser.txt", "parser amended\n", "amend! add parser\n\nadd parser")


@pytest.mark.parametrize(
    "fixups,squashed",
    [
        ((SQUASH,), 1),
        ((AMEND,), 1),
        ((SQUASH, AMEND), 2),
    ],
    ids=["squash!", "amend!", "squash! and amend! together"],
)
def test_squash_and_amend_commits_count_as_fixups_and_need_no_editor(
    base, fixups, squashed
):
    git = RealGit(base)
    feature = feature_with_fixups(git, base, fixups=fixups)
    failing_editor = {**ENV, "GIT_EDITOR": "false"}

    done = run_script(
        feature, str(feature.worktree), feature.base, env=failing_editor
    )

    assert (done.returncode, done.stdout, subjects_above(git, feature)) == (
        0,
        "squashed %d fixups on F onto %s; head %s\n"
        % (squashed, feature.base, git.must(feature.root, "rev-parse", "F")),
        ("add parser", "add lexer"),
    ), done.stderr


@pytest.mark.parametrize(
    "hook,stdout",
    [
        (
            failing_commit_hook,
            "stopped on 'fixup! add parser' (conflict or other failure); F kept at %s\n",
        ),
        (
            refusing_rebase_hook,
            "stopped (conflict or other failure); F kept at %s\n",
        ),
    ],
    ids=[
        "a hook fails the pick of the fixup (git reports the commit)",
        "a hook refuses the rebase (no commit being applied)",
    ],
)
def test_a_stop_by_a_hook_is_undone_and_reported(base, hook, stdout):
    git = RealGit(base)
    feature = feature_with_fixups(git, base)
    hook(git, feature)

    done = run_script(feature, str(feature.worktree), feature.base)

    assert (
        done.returncode,
        done.stdout,
        git.must(feature.root, "rev-parse", "F"),
        rebase_dir_exists(git, feature),
    ) == (3, stdout % feature.head, feature.head, False), done.stderr


@pytest.mark.parametrize(
    "setup,base_arg,stderr",
    [
        (
            feature_unchanged,
            "nosuch",
            "unknown base nosuch\n",
        ),
        (
            detached_feature,
            "main",
            "not on a branch (HEAD is detached)\n",
        ),
        (
            dirty_tracked_file_in_feature,
            "main",
            "working tree has changes; commit or stash them first\n",
        ),
        (
            rebase_started_in_feature,
            "main",
            "not on a branch (HEAD is detached)\nrebase in progress\n",
        ),
        (
            detached_feature,
            "nosuch",
            "not on a branch (HEAD is detached)\nunknown base nosuch\n",
        ),
    ],
    ids=[
        "unknown base, which suppresses the ancestor check",
        "detached head",
        "changes to a tracked file",
        "rebase in progress (which detaches head too)",
        "several reasons, one line each in the acceptance's order",
    ],
)
def test_input_is_refused_with_each_reason_on_stderr_and_nothing_written(
    base, setup, base_arg, stderr
):
    git = RealGit(base)
    feature = feature_with_fixups(git, base)
    setup(git, feature)
    head_before = git.must(feature.worktree, "rev-parse", "HEAD")

    done = run_script(feature, str(feature.worktree), base_arg)

    assert (
        done.returncode,
        done.stdout,
        done.stderr,
        git.must(feature.worktree, "rev-parse", "HEAD"),
    ) == (2, "", stderr, head_before)


def test_a_dirty_tree_and_a_detached_head_are_both_named_in_order(base):
    git = RealGit(base)
    feature = feature_with_fixups(git, base)
    detached_feature(git, feature)
    dirty_tracked_file_in_feature(git, feature)

    done = run_script(feature, str(feature.worktree), "nosuch")

    assert (done.returncode, done.stdout, done.stderr) == (
        2,
        "",
        "not on a branch (HEAD is detached)\n"
        "working tree has changes; commit or stash them first\n"
        "unknown base nosuch\n",
    )


def test_untracked_files_do_not_refuse_the_squash(base):
    git = RealGit(base)
    feature = feature_with_fixups(git, base)
    untracked_file_in_feature(git, feature)

    done = run_script(feature, str(feature.worktree), feature.base)

    assert (done.returncode, done.stderr) == (0, "")


def test_a_base_that_is_no_ancestor_of_the_branch_is_refused(base):
    git = RealGit(base)
    feature = feature_with_fixups(git, base, main_moved=True)

    done = run_script(feature, str(feature.worktree), "main")

    assert (done.returncode, done.stdout, done.stderr) == (
        2,
        "",
        "main is not an ancestor of F\n",
    )


def test_a_directory_that_is_no_git_work_tree_is_refused_alone(base):
    git = RealGit(base)
    feature = feature_with_fixups(git, base)
    plain = base / "plain"
    plain.mkdir()

    done = run_script(feature, str(plain), "nosuch")

    assert (done.returncode, done.stdout, done.stderr) == (
        2,
        "",
        "not a git work tree: %s\n" % plain,
    )


@pytest.mark.parametrize(
    "extra",
    [
        [],
        ["only-one"],
        ["one", "two", "three"],
        ["-x", "main"],
        ["feature", "--main"],
    ],
    ids=[
        "no arguments",
        "one argument",
        "three arguments",
        "an option as the worktree",
        "an option as the base",
    ],
)
def test_a_usage_error_is_reported_alone(base, extra):
    git = RealGit(base)
    feature = feature_with_fixups(git, base)

    done = run_script(feature, *extra)

    assert (done.returncode, done.stdout, done.stderr) == (2, "", USAGE)


def test_a_relative_worktree_resolves_against_the_callers_directory(base):
    git = RealGit(base)
    feature = feature_with_fixups(git, base)

    done = run_script(feature, "feature", feature.base, cwd=base)

    assert (done.returncode, done.stdout) == (
        0,
        "squashed 1 fixups on F onto %s; head %s\n"
        % (feature.base, git.must(feature.root, "rev-parse", "F")),
    ), done.stderr


def test_a_signal_while_git_is_mid_rebase_leaves_the_branch_where_it_was(base):
    git = RealGit(base)
    feature = feature_with_fixups(git, base)
    marker = base / "hook-running"
    slow_commit_hook(marker)(git, feature)
    proc = subprocess.Popen(
        [str(SQUASH_SCRIPT), str(feature.worktree), feature.base],
        cwd=feature.root,
        env=ENV,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
    )

    try:
        deadline = time.time() + 20
        while not marker.exists():
            assert time.time() < deadline, "the hook never ran"
            time.sleep(0.01)
        proc.send_signal(signal.SIGTERM)
        stdout, stderr = proc.communicate(timeout=TIMEOUT)
    finally:
        if proc.poll() is None:
            proc.kill()
            proc.communicate()

    assert (
        proc.returncode,
        stdout,
        git.must(feature.root, "rev-parse", "F"),
        rebase_dir_exists(git, feature),
    ) == (
        143,
        "interrupted by signal 15; F kept at %s\n" % feature.head,
        feature.head,
        False,
    ), stderr
