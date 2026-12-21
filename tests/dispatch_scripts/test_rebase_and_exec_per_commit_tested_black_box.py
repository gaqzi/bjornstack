"""rebase-and-exec-per-commit --tested, the real script run as a subprocess against real git.

One test per scenario of the story (nothing moved, moved but unchanged, a
changed commit, a failing head, a conflict), then the refusals and the
two-argument form. The command appends the commit it runs on to a file R
outside the worktree. The parsing and the changed-commit rule are rows in
test_rebase_and_exec_per_commit_tested_unit.py.
"""

import subprocess

import pytest

from dispatch_scripts.git_driver import ENV, RealGit
from dispatch_scripts.repos import (
    dirty_tracked_file_in_feature,
    feature_repo,
    squashed_fixup_feature,
    subdir_feature,
)
from dispatch_scripts.script_shim import REBASE_SCRIPT

pytestmark = pytest.mark.slow

APPEND_COMMIT = "git rev-parse HEAD >> %s"


def run_tested(feature, tested, log, onto, command, *, cwd=None, worktree=None):
    return subprocess.run(
        [
            str(REBASE_SCRIPT),
            "--tested", tested,
            "--worktree", str(worktree or feature.worktree),
            "--log", str(log),
            onto,
            command,
        ],
        cwd=cwd or feature.root,
        env=ENV,
        capture_output=True,
        text=True,
        check=False,
    )


def rebase_in_progress(git, feature):
    return (
        feature.worktree / git.must(feature.worktree, "rev-parse", "--git-path", "rebase-merge")
    ).exists()


def commits_run_on(runs):
    return runs.read_text().split() if runs.exists() else None


def first_run(runs):
    return (commits_run_on(runs) or ["no run"])[0]


def last_run(runs):
    return (commits_run_on(runs) or ["no run"])[-1]


def test_nothing_moved_and_nothing_changed_runs_nothing(base):
    git = RealGit(base)
    feature = feature_repo(git, base)
    m = git.must(feature.root, "rev-parse", "main~1")
    log = base / "rebase.log"
    runs = base / "runs"

    done = run_tested(feature, feature.head, log, m, APPEND_COMMIT % runs)

    assert (
        done.returncode,
        done.stdout,
        git.must(feature.root, "rev-parse", "F"),
        commits_run_on(runs),
    ) == (
        0,
        "ran nothing: F at %s already on %s; log %s\n" % (feature.head, m, log),
        feature.head,
        None,
    ), done.stderr


def test_a_rebase_that_changed_no_commit_runs_the_command_once_on_the_new_head(base):
    git = RealGit(base)
    feature = feature_repo(git, base)
    log = base / "rebase.log"
    runs = base / "runs"

    done = run_tested(feature, feature.head, log, feature.m2, APPEND_COMMIT % runs)

    new_head = git.must(feature.root, "rev-parse", "F")
    assert (
        done.returncode,
        done.stdout,
        git.must(feature.root, "log", "--reverse", "--format=%s", feature.m2 + "..F"),
        new_head != feature.head,
        commits_run_on(runs),
    ) == (
        0,
        "passed on head %s of F onto %s; log %s\n" % (new_head, feature.m2, log),
        "add one\nadd two",
        True,
        [new_head],
    ), done.stderr


def test_a_commit_whose_content_changed_runs_the_command_on_every_commit(base):
    git = RealGit(base)
    feature = squashed_fixup_feature(
        git, base, lexer=("lexer.txt", "lexer\n", "add lexer")
    )
    log = base / "rebase.log"
    runs = base / "runs"

    done = run_tested(
        feature, feature.tested_head, log, feature.m2, APPEND_COMMIT % runs
    )

    new_head = git.must(feature.root, "rev-parse", "F")
    assert (
        done.returncode,
        done.stdout,
        git.must(feature.root, "rev-list", "--count", feature.m2 + "..F"),
        last_run(runs) == new_head,
        len(commits_run_on(runs) or []),
    ) == (
        0,
        "passed 2 commits of F onto %s; log %s\n" % (feature.m2, log),
        "2",
        True,
        2,
    ), done.stderr


SEVEN_LINES = "1\n2\n3\n4\n5\n6\n7\n"
FIRST_EDITS_LINE_FIVE = ("README", "1\n2\n3\n4\nfive\n6\n7\n", "edit readme")


@pytest.mark.parametrize(
    "line_two",
    [
        pytest.param("two", id="the context line changed"),
        pytest.param("2 ", id="the context line gained a trailing space"),
    ],
)
def test_a_commit_whose_context_changed_runs_the_command_on_every_commit(base, line_two):
    git = RealGit(base)
    feature = feature_repo(
        git,
        base,
        readme=SEVEN_LINES,
        first=FIRST_EDITS_LINE_FIVE,
        m2_file=("README", "1\n%s\n3\n4\n5\n6\n7\n" % line_two),
    )
    log = base / "rebase.log"
    runs = base / "runs"

    done = run_tested(feature, feature.head, log, feature.m2, APPEND_COMMIT % runs)

    new_head = git.must(feature.root, "rev-parse", "F")
    assert (
        done.returncode,
        done.stdout,
        len(commits_run_on(runs) or []),
        last_run(runs) == new_head,
    ) == (
        0,
        "passed 2 commits of F onto %s; log %s\n" % (feature.m2, log),
        2,
        True,
    ), done.stderr


@pytest.mark.parametrize(
    "key,value",
    [
        pytest.param("log.abbrevCommit", "true", id="log.abbrevCommit"),
        pytest.param("format.pretty", "format:%h %s", id="format.pretty"),
    ],
)
def test_a_log_setting_in_the_repo_does_not_hide_a_changed_context(base, key, value):
    git = RealGit(base)
    feature = feature_repo(
        git,
        base,
        readme=SEVEN_LINES,
        first=FIRST_EDITS_LINE_FIVE,
        m2_file=("README", "1\ntwo\n3\n4\n5\n6\n7\n"),
    )
    git.must(feature.root, "config", key, value)
    log = base / "rebase.log"
    runs = base / "runs"

    done = run_tested(feature, feature.head, log, feature.m2, APPEND_COMMIT % runs)

    assert (done.returncode, done.stdout, len(commits_run_on(runs) or [])) == (
        0,
        "passed 2 commits of F onto %s; log %s\n" % (feature.m2, log),
        2,
    ), done.stderr


def test_a_diff_driver_that_hides_the_change_does_not_hide_a_changed_commit(base):
    git = RealGit(base)
    feature = feature_repo(
        git,
        base,
        readme=SEVEN_LINES,
        first=FIRST_EDITS_LINE_FIVE,
        m2_file=("README", "1\ntwo\n3\n4\n5\n6\n7\n"),
    )
    git.must(feature.root, "config", "diff.lossy.textconv", "wc -l <")
    info = feature.root / ".git" / "info"
    info.mkdir(exist_ok=True)
    (info / "attributes").write_text("README diff=lossy\n")
    log = base / "rebase.log"
    runs = base / "runs"

    done = run_tested(feature, feature.head, log, feature.m2, APPEND_COMMIT % runs)

    assert (done.returncode, done.stdout, len(commits_run_on(runs) or [])) == (
        0,
        "passed 2 commits of F onto %s; log %s\n" % (feature.m2, log),
        2,
    ), done.stderr


def test_diff_relative_run_from_a_subdirectory_does_not_hide_a_change_outside_it(base):
    git = RealGit(base)
    feature = subdir_feature(
        git,
        base,
        readme=SEVEN_LINES,
        first=FIRST_EDITS_LINE_FIVE,
        second=("d/y.txt", "y\n", "add y"),
        m2_file=("README", "1\ntwo\n3\n4\n5\n6\n7\n"),
    )
    git.must(feature.root, "config", "diff.relative", "true")
    log = base / "rebase.log"
    runs = base / "runs"

    done = run_tested(
        feature,
        feature.head,
        log,
        feature.m2,
        APPEND_COMMIT % runs,
        worktree=feature.worktree / "d",
    )

    assert (done.returncode, done.stdout, len(commits_run_on(runs) or [])) == (
        0,
        "passed 2 commits of F onto %s; log %s\n" % (feature.m2, log),
        2,
    ), done.stderr


def test_a_run_started_in_a_subdirectory_runs_the_head_at_the_top_of_the_work_tree(base):
    git = RealGit(base)
    feature = subdir_feature(git, base)
    log = base / "rebase.log"
    runs = base / "runs"
    cwds = base / "cwds"

    done = run_tested(
        feature,
        feature.head,
        log,
        feature.m2,
        "pwd -P >> %s; %s" % (cwds, APPEND_COMMIT % runs),
        worktree=feature.worktree / "d",
    )

    new_head = git.must(feature.root, "rev-parse", "F")
    assert (done.returncode, commits_run_on(runs), commits_run_on(cwds)) == (
        0,
        [new_head],
        [str(feature.worktree.resolve())],
    ), done.stderr


def test_a_squashed_commit_alone_in_the_branch_is_run_once_for_its_one_commit(base):
    git = RealGit(base)
    feature = squashed_fixup_feature(git, base)
    log = base / "rebase.log"
    runs = base / "runs"

    done = run_tested(
        feature, feature.tested_head, log, feature.m2, APPEND_COMMIT % runs
    )

    assert (done.returncode, done.stdout, commits_run_on(runs) == [git.must(feature.root, "rev-parse", "F")]) == (
        0,
        "passed 1 commits of F onto %s; log %s\n" % (feature.m2, log),
        True,
    ), done.stderr


def test_a_failing_command_on_the_new_head_keeps_the_branch(base):
    git = RealGit(base)
    feature = feature_repo(git, base)
    log = base / "rebase.log"
    runs = base / "runs"

    done = run_tested(
        feature,
        feature.head,
        log,
        feature.m2,
        (APPEND_COMMIT % runs) + "; test ! -f two.txt",
    )

    assert (
        done.returncode,
        done.stdout,
        git.must(feature.root, "rev-parse", "F"),
        rebase_in_progress(git, feature),
        len(commits_run_on(runs) or []),
        git.run(
            feature.root, "merge-base", "--is-ancestor", feature.m2, first_run(runs)
        ).exit_code,
    ) == (
        1,
        "failed on 'add two' (%s); F kept at %s; log %s\n"
        % (first_run(runs), feature.head, log),
        feature.head,
        False,
        1,
        0,
    ), done.stderr


def test_a_failure_on_one_commit_of_the_every_commit_run_keeps_the_branch_at_its_head_before_the_run(
    base,
):
    git = RealGit(base)
    feature = squashed_fixup_feature(
        git, base, lexer=("lexer.txt", "lexer\n", "add lexer")
    )
    log = base / "rebase.log"
    runs = base / "runs"

    done = run_tested(
        feature,
        feature.tested_head,
        log,
        feature.m2,
        (APPEND_COMMIT % runs) + "; test ! -f lexer.txt",
    )

    assert (
        done.returncode,
        done.stdout,
        git.must(feature.root, "rev-parse", "F"),
        rebase_in_progress(git, feature),
    ) == (
        1,
        "failed on 'add lexer' (%s); F kept at %s; log %s\n"
        % (last_run(runs), feature.head, log),
        feature.head,
        False,
    ), done.stderr


def test_a_conflict_runs_nothing(base):
    git = RealGit(base)
    feature = feature_repo(
        git,
        base,
        readme="one\ntwo\n",
        first=("README", "one\nchanged by F\n", "edit readme"),
        m2_file=("README", "one\nchanged by main\n"),
    )
    log = base / "rebase.log"
    runs = base / "runs"

    done = run_tested(feature, feature.head, log, feature.m2, APPEND_COMMIT % runs)

    assert (
        done.returncode,
        done.stdout,
        git.must(feature.root, "rev-parse", "F"),
        rebase_in_progress(git, feature),
        commits_run_on(runs),
    ) == (
        3,
        "stopped on 'edit readme' (conflict or other failure); F kept at %s; log %s\n"
        % (feature.head, log),
        feature.head,
        False,
        None,
    ), done.stderr


def test_an_unknown_tested_head_is_refused_after_the_repo_state_reasons_before_any_write(
    base,
):
    git = RealGit(base)
    feature = feature_repo(git, base)
    dirty_tracked_file_in_feature(git, feature)
    log = base / "rebase.log"
    runs = base / "runs"
    unknown = "0" * 40

    done = run_tested(feature, unknown, log, feature.m2, APPEND_COMMIT % runs)

    assert (
        done.returncode,
        done.stdout,
        done.stderr,
        git.must(feature.root, "rev-parse", "F"),
        log.exists(),
        commits_run_on(runs),
    ) == (
        2,
        "",
        "working tree has changes; commit or stash them first\n"
        "unknown tested head %s\n" % unknown,
        feature.head,
        False,
        None,
    )


def test_a_tested_with_no_value_is_refused_with_the_usage_line(base):
    git = RealGit(base)
    feature = feature_repo(git, base)

    done = subprocess.run(
        [str(REBASE_SCRIPT), "main", "true", "--tested"],
        cwd=feature.worktree,
        env=ENV,
        capture_output=True,
        text=True,
        check=False,
    )

    assert (done.returncode, done.stdout, done.stderr) == (
        2,
        "",
        "usage: rebase-and-exec-per-commit [--worktree <path>] [--log <file>] "
        "[--tested <head>] <onto> <command>\n",
    )


def run_two_argument_form(feature, tested, onto, command):
    return subprocess.run(
        [str(REBASE_SCRIPT), "--tested", tested, onto, command],
        cwd=feature.worktree,
        env=ENV,
        capture_output=True,
        text=True,
        check=False,
    )


def test_the_two_argument_form_runs_once_on_a_moved_head_and_prints_nothing(base):
    git = RealGit(base)
    feature = feature_repo(git, base)
    runs = base / "runs"

    done = run_two_argument_form(feature, feature.head, feature.m2, APPEND_COMMIT % runs)

    new_head = git.must(feature.root, "rev-parse", "F")
    assert (done.returncode, done.stdout, commits_run_on(runs)) == (
        0,
        "",
        [new_head],
    ), done.stderr


def test_the_two_argument_form_stops_on_a_conflict_with_exit_3(base):
    git = RealGit(base)
    feature = feature_repo(
        git,
        base,
        readme="one\ntwo\n",
        first=("README", "one\nchanged by F\n", "edit readme"),
        m2_file=("README", "one\nchanged by main\n"),
    )
    runs = base / "runs"

    done = run_two_argument_form(feature, feature.head, feature.m2, APPEND_COMMIT % runs)

    assert (
        done.returncode,
        git.must(feature.root, "rev-parse", "F"),
        commits_run_on(runs),
    ) == (3, feature.head, None), done.stderr


def test_the_two_argument_form_exits_1_when_the_command_fails_on_the_new_head(base):
    git = RealGit(base)
    feature = feature_repo(git, base)
    runs = base / "runs"

    done = run_two_argument_form(
        feature, feature.head, feature.m2, (APPEND_COMMIT % runs) + "; false"
    )

    assert (
        done.returncode,
        done.stdout,
        git.must(feature.root, "rev-parse", "F"),
        rebase_in_progress(git, feature),
    ) == (1, "", feature.head, False), done.stderr


def test_the_two_argument_form_runs_nothing_when_nothing_moved_or_changed(base):
    git = RealGit(base)
    feature = feature_repo(git, base)
    m = git.must(feature.root, "rev-parse", "main~1")
    runs = base / "runs"

    done = run_two_argument_form(feature, feature.head, m, APPEND_COMMIT % runs)

    assert (
        done.returncode,
        done.stdout,
        git.must(feature.root, "rev-parse", "F"),
        commits_run_on(runs),
    ) == (0, "Current branch F is up to date.\n", feature.head, None), done.stderr
