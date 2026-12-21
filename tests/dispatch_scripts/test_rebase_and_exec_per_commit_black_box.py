"""The real rebase-and-exec-per-commit script, run as a subprocess against real git.

Only the two cases that need git's own exec environment (the GIT_DIR git sets
for a `git rebase --exec` child) are black-box here; the failing-command
report is a case of the fake-git tests. Each case is a linked worktree on S,
two commits above main, clean. The `--worktree`/`--log` form is run from the
main checkout against a feature worktree, as the coordinator runs it.
"""

import subprocess

import pytest

from dispatch_scripts.git_driver import ENV, RealGit
from dispatch_scripts.repos import feature_repo, linked_worktree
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


def run_from_main_checkout(feature, log, onto, command):
    return subprocess.run(
        [
            str(REBASE_SCRIPT),
            "--worktree", str(feature.worktree),
            "--log", str(log),
            onto,
            command,
        ],
        cwd=feature.root,
        env=ENV,
        capture_output=True,
        text=True,
        check=False,
    )


def subjects_above(git, feature, base_rev):
    return tuple(
        git.must(feature.root, "log", "--reverse", "--format=%s", base_rev + "..F").split("\n")
    )


def test_a_feature_branch_is_rebased_and_tested_from_outside_its_worktree(base):
    git = RealGit(base)
    feature = feature_repo(git, base)
    log = base / "rebase.log"

    done = run_from_main_checkout(feature, log, feature.m2, "true")

    assert (
        done.returncode,
        done.stdout,
        git.must(feature.root, "merge-base", "F", "main"),
        subjects_above(git, feature, feature.m2),
    ) == (
        0,
        "passed 2 commits of F onto %s; log %s\n" % (feature.m2, log),
        feature.m2,
        ("add one", "add two"),
    ), done.stderr


def test_a_git_dir_in_the_environment_does_not_point_the_script_at_another_repository(
    base,
):
    git = RealGit(base)
    feature = feature_repo(git, base)
    other = base / "other"
    other.mkdir()
    git.must(other, "init", "-q", "-b", "elsewhere")
    git.must(other, "commit", "-q", "--allow-empty", "-m", "unrelated")
    log = base / "rebase.log"

    done = subprocess.run(
        [
            str(REBASE_SCRIPT),
            "--worktree", str(feature.worktree),
            "--log", str(log),
            feature.m2,
            "true",
        ],
        cwd=feature.root,
        env={**ENV, "GIT_DIR": str(other / ".git")},
        capture_output=True,
        text=True,
        check=False,
    )

    assert (
        done.returncode,
        done.stdout,
        git.must(feature.root, "merge-base", "F", "main"),
        subjects_above(git, feature, feature.m2),
    ) == (
        0,
        "passed 2 commits of F onto %s; log %s\n" % (feature.m2, log),
        feature.m2,
        ("add one", "add two"),
    ), done.stderr


def test_the_log_is_replaced_and_holds_stdout_and_stderr_in_the_order_printed(base):
    git = RealGit(base)
    feature = feature_repo(git, base)
    log = base / "rebase.log"
    log.write_text("stale\n")

    run_from_main_checkout(feature, log, feature.m2, "true")

    assert [
        line
        for line in log.read_text().splitlines()
        if line.startswith(("passed ", "Successfully ", "stale"))
    ] == [
        "passed add one",
        "passed add two",
        "Successfully rebased and updated refs/heads/F.",
    ], "expected the log to hold the run's output only, stdout lines before git's closing stderr line"


def test_a_failing_commit_leaves_the_branch_where_it_was(base):
    git = RealGit(base)
    feature = feature_repo(
        git, base, second=("broken", "x\n", "add broken")
    )
    log = base / "rebase.log"
    replayed = base / "replayed"

    done = run_from_main_checkout(
        feature,
        log,
        feature.m2,
        "git rev-parse HEAD > %s; test ! -f broken" % replayed,
    )

    assert (
        done.returncode,
        done.stdout,
        git.must(feature.root, "rev-parse", "F"),
        "command failed on 'add broken'" in log.read_text(),
    ) == (
        1,
        "failed on 'add broken' (%s); F kept at %s; log %s\n"
        % (replayed.read_text().strip(), feature.head, log),
        feature.head,
        True,
    ), done.stderr


def test_a_conflict_is_reported_in_one_line_and_kept_in_the_log(base):
    git = RealGit(base)
    feature = feature_repo(
        git,
        base,
        readme="one\ntwo\n",
        first=("README", "one\nchanged by F\n", "edit readme"),
        m2_file=("README", "one\nchanged by main\n"),
    )
    log = base / "rebase.log"

    done = run_from_main_checkout(feature, log, feature.m2, "true")

    assert (
        done.returncode,
        done.stdout,
        git.must(feature.root, "rev-parse", "F"),
        (feature.worktree / git.must(feature.worktree, "rev-parse", "--git-path", "rebase-merge")).exists(),
        "conflict in README" in log.read_text().splitlines(),
    ) == (
        3,
        "stopped on 'edit readme' (conflict or other failure); F kept at %s; log %s\n"
        % (feature.head, log),
        feature.head,
        False,
        True,
    ), done.stderr


def test_input_is_refused_before_any_write(base):
    git = RealGit(base)
    feature = feature_repo(git, base)
    log = base / "rebase.log"

    done = run_from_main_checkout(feature, log, feature.m2, "")

    assert (done.returncode, done.stderr, done.stdout, log.exists()) == (
        2,
        "empty command\n",
        "",
        False,
    )
