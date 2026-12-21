"""The real save-diff script, run as a subprocess against real git in the caller's repository.

The two acceptance scenarios are black-box here (a range written to the named
file and an unknown commit that writes nothing). The remaining cases are what
only real git can answer: that the file holds git's own bytes, the count for a
rename, a binary file and an empty diff, a replaced file, every input
refusal's wording and order, a relative file path and the usage errors. The
pure rules (argument shapes, the summary line, the count) are in
test_save_diff_unit.py.
"""

import subprocess

import pytest

from dispatch_scripts.git_driver import ENV, RealGit
from dispatch_scripts.repos import (
    nothing_changed,
    one_binary_file_added,
    one_file_renamed,
    ranged_repo,
    two_files_changed,
)
from dispatch_scripts.script_shim import SAVE_DIFF_SCRIPT

pytestmark = pytest.mark.slow

USAGE = "usage: save-diff <from> <to> <file>\n"
TIMEOUT = 60


def run_script(cwd, *argv):
    return subprocess.run(
        [str(SAVE_DIFF_SCRIPT), *argv],
        cwd=cwd,
        env=ENV,
        capture_output=True,
        text=True,
        check=False,
        timeout=TIMEOUT,
    )


def git_diff_bytes(root, *argv):
    return subprocess.run(
        ["git", "diff", *argv],
        cwd=root,
        env=ENV,
        capture_output=True,
        check=True,
    ).stdout


def test_a_range_is_written_to_the_file_the_call_names(base):
    git = RealGit(base)
    ranged = ranged_repo(git, base)
    out = base / "p.diff"

    done = run_script(ranged.root, ranged.b, ranged.f, str(out))

    assert (done.returncode, done.stdout, out.read_bytes()) == (
        0,
        "wrote %s: 2 files changed\n" % out,
        git_diff_bytes(ranged.root, ranged.b, ranged.f),
    ), done.stderr
    assert out.read_bytes() != b""


def test_an_unknown_commit_writes_nothing(base):
    git = RealGit(base)
    ranged = ranged_repo(git, base)
    out = base / "p.diff"

    done = run_script(ranged.root, ranged.b, "nosuchref", str(out))

    assert (done.returncode, done.stdout, done.stderr, out.exists()) == (
        2,
        "",
        "unknown commit nosuchref\n",
        False,
    )


@pytest.mark.parametrize(
    "change,count",
    [
        (one_file_renamed, 1),
        (one_binary_file_added, 1),
        (nothing_changed, 0),
    ],
    ids=["a rename counts once", "a binary file counts once", "an empty diff"],
)
def test_the_count_is_the_lines_of_git_diff_name_only(base, change, count):
    git = RealGit(base)
    ranged = ranged_repo(git, base, change=change)
    out = base / "p.diff"

    done = run_script(ranged.root, ranged.b, ranged.f, str(out))

    assert (done.returncode, done.stdout, out.read_bytes()) == (
        0,
        "wrote %s: %d files changed\n" % (out, count),
        git_diff_bytes(ranged.root, ranged.b, ranged.f),
    ), done.stderr


def test_a_file_that_exists_is_replaced(base):
    git = RealGit(base)
    ranged = ranged_repo(git, base, change=two_files_changed)
    out = base / "p.diff"
    out.write_text("old contents that are longer than nothing\n" * 500)

    done = run_script(ranged.root, ranged.b, ranged.f, str(out))

    assert (done.returncode, out.read_bytes()) == (
        0,
        git_diff_bytes(ranged.root, ranged.b, ranged.f),
    ), done.stderr


@pytest.mark.parametrize(
    "from_to,stderr_for",
    [
        (("nosuch1", "F"), "unknown commit nosuch1\n"),
        (("B", "nosuch2"), "unknown commit nosuch2\n"),
        (("nosuch1", "nosuch2"), "unknown commit nosuch1\nunknown commit nosuch2\n"),
    ],
    ids=["an unknown from", "an unknown to", "both unknown, from first"],
)
def test_each_unknown_commit_is_named_on_its_own_line(base, from_to, stderr_for):
    git = RealGit(base)
    ranged = ranged_repo(git, base)
    out = base / "p.diff"
    named = {"B": ranged.b, "F": ranged.f}
    argv = [named.get(part, part) for part in from_to]

    done = run_script(ranged.root, *argv, str(out))

    assert (done.returncode, done.stdout, done.stderr, out.exists()) == (
        2,
        "",
        stderr_for,
        False,
    )


def test_a_missing_output_directory_is_refused_and_nothing_is_written(base):
    git = RealGit(base)
    ranged = ranged_repo(git, base)
    missing = base / "nosuchdir"

    done = run_script(ranged.root, ranged.b, ranged.f, str(missing / "p.diff"))

    assert (done.returncode, done.stdout, done.stderr, missing.exists()) == (
        2,
        "",
        "output directory missing: %s\n" % missing,
        False,
    )


def test_every_reason_at_once_is_named_one_line_each_in_the_acceptance_order(base):
    git = RealGit(base)
    ranged = ranged_repo(git, base)
    missing = base / "nosuchdir"

    done = run_script(ranged.root, "nosuch1", "nosuch2", str(missing / "p.diff"))

    assert (done.returncode, done.stdout, done.stderr, missing.exists()) == (
        2,
        "",
        "unknown commit nosuch1\n"
        "unknown commit nosuch2\n"
        "output directory missing: %s\n" % missing,
        False,
    )


def test_outside_a_git_repository_is_refused_before_the_commits_are_looked_up(base):
    plain = base / "plain"
    plain.mkdir()
    out = base / "p.diff"

    done = run_script(plain, "nosuch1", "nosuch2", str(out))

    assert (done.returncode, done.stdout, done.stderr, out.exists()) == (
        2,
        "",
        "not in a git repository\n",
        False,
    )


def test_outside_a_git_repository_a_missing_output_directory_is_named_first(base):
    plain = base / "plain"
    plain.mkdir()
    missing = base / "nosuchdir"

    done = run_script(plain, "nosuch1", "nosuch2", str(missing / "p.diff"))

    assert (done.returncode, done.stdout, done.stderr, missing.exists()) == (
        2,
        "",
        "output directory missing: %s\nnot in a git repository\n" % missing,
        False,
    )


@pytest.mark.parametrize(
    "argv",
    [
        [],
        ["B", "F"],
        ["B", "F", "p.diff", "extra"],
        ["B", "F", "-x"],
        ["--help"],
    ],
    ids=[
        "no arguments",
        "two arguments",
        "four arguments",
        "an unknown option",
        "--help",
    ],
)
def test_a_usage_error_is_reported_alone(base, argv):
    git = RealGit(base)
    ranged = ranged_repo(git, base)

    done = run_script(ranged.root, *argv)

    assert (done.returncode, done.stdout, done.stderr) == (2, "", USAGE)
    assert not (ranged.root / "p.diff").exists()


def test_a_relative_file_resolves_against_the_callers_directory_and_is_printed_as_given(
    base,
):
    git = RealGit(base)
    ranged = ranged_repo(git, base)

    done = run_script(ranged.root, ranged.b, ranged.f, "p.diff")

    assert (done.returncode, done.stdout, (ranged.root / "p.diff").read_bytes()) == (
        0,
        "wrote p.diff: 2 files changed\n",
        git_diff_bytes(ranged.root, ranged.b, ranged.f),
    ), done.stderr
