"""The real make-ledger script, run as a subprocess against real git from outside the repository.

The two acceptance scenarios are black-box here (the dir and the exclude line
made once, then a second run that changes nothing). The remaining cases are
what only a real repository can answer: lines that look alike, an existing
dir, a trailing slash, a linked worktree's shared exclude file, a missing or
unterminated exclude file, each refusal's wording and order, and the usage
errors.
"""

import subprocess

import pytest

from dispatch_scripts.git_driver import ENV, RealGit
from dispatch_scripts.repos import linked_worktree
from dispatch_scripts.script_shim import MAKE_LEDGER_SCRIPT

pytestmark = pytest.mark.slow

USAGE = "usage: make-ledger <ledger dir>\n"
TIMEOUT = 60


def run_script(cwd, *argv):
    return subprocess.run(
        [str(MAKE_LEDGER_SCRIPT), *argv],
        cwd=cwd,
        env=ENV,
        capture_output=True,
        text=True,
        check=False,
        timeout=TIMEOUT,
    )


def new_repo(base):
    root = base / "repo"
    root.mkdir()
    RealGit(base).must(root, "init", "-q", "-b", "main")
    return root


def exclude_lines(root):
    return (root / ".git" / "info" / "exclude").read_text().splitlines()


def test_the_ledger_dir_and_the_exclude_line_are_made(base):
    root = new_repo(base)
    ledger = root / ".dispatch" / "feat-a"

    done = run_script(base, str(ledger))

    assert (
        done.returncode,
        done.stdout,
        ledger.is_dir(),
        exclude_lines(root).count(".dispatch/"),
    ) == (
        0,
        "ledger %s; .dispatch/ added to %s\n"
        % (ledger, root / ".git" / "info" / "exclude"),
        True,
        1,
    ), done.stderr


def test_a_second_run_changes_nothing(base):
    root = new_repo(base)
    ledger = root / ".dispatch" / "feat-a"
    run_script(base, str(ledger))
    before = (root / ".git" / "info" / "exclude").read_bytes()

    done = run_script(base, str(ledger))

    assert (done.returncode, done.stdout, (root / ".git" / "info" / "exclude").read_bytes()) == (
        0,
        "ledger %s; .dispatch/ already in %s\n"
        % (ledger, root / ".git" / "info" / "exclude"),
        before,
    ), done.stderr
    assert exclude_lines(root).count(".dispatch/") == 1


@pytest.mark.parametrize("other", ["/.dispatch/", ".dispatch"])
def test_a_line_that_is_not_exactly_the_one_is_left_alone_and_the_line_is_added(
    base, other
):
    root = new_repo(base)
    exclude = root / ".git" / "info" / "exclude"
    exclude.write_text(other + "\n")
    ledger = root / ".dispatch" / "feat-a"

    done = run_script(base, str(ledger))

    assert (done.returncode, exclude.read_text()) == (
        0,
        other + "\n.dispatch/\n",
    ), done.stderr
    assert done.stdout.endswith("added to %s\n" % exclude)


def test_a_ledger_dir_that_exists_is_not_an_error(base):
    root = new_repo(base)
    ledger = root / ".dispatch" / "feat-a"
    ledger.mkdir(parents=True)
    (ledger / "ledger.md").write_text("kept\n")

    done = run_script(base, str(ledger))

    assert (done.returncode, (ledger / "ledger.md").read_text()) == (0, "kept\n"), (
        done.stderr
    )


def test_a_trailing_slash_is_accepted_and_the_dir_is_printed_as_given(base):
    root = new_repo(base)
    given = str(root / ".dispatch" / "feat-a") + "/"

    done = run_script(base, given)

    assert (done.returncode, done.stdout, (root / ".dispatch" / "feat-a").is_dir()) == (
        0,
        "ledger %s; .dispatch/ added to %s\n"
        % (given, root / ".git" / "info" / "exclude"),
        True,
    ), done.stderr


def test_in_a_linked_worktree_the_line_goes_in_the_common_exclude_file(base):
    git = RealGit(base)
    linked = linked_worktree(git, base)
    common = base / "repo" / ".git" / "info" / "exclude"
    ledger = linked / ".dispatch" / "feat-a"

    done = run_script(base, str(ledger))

    assert (done.returncode, done.stdout, common.read_text().splitlines().count(".dispatch/")) == (
        0,
        "ledger %s; .dispatch/ added to %s\n" % (ledger, common),
        1,
    ), done.stderr


def test_a_missing_info_dir_and_exclude_file_are_created(base):
    root = new_repo(base)
    info = root / ".git" / "info"
    for entry in info.iterdir():
        entry.unlink()
    info.rmdir()

    done = run_script(base, str(root / ".dispatch" / "feat-a"))

    assert (done.returncode, (info / "exclude").read_text()) == (0, ".dispatch/\n"), (
        done.stderr
    )


def test_an_exclude_file_without_a_final_newline_gets_one_before_the_line(base):
    root = new_repo(base)
    exclude = root / ".git" / "info" / "exclude"
    exclude.write_text("*.log")

    done = run_script(base, str(root / ".dispatch" / "feat-a"))

    assert (done.returncode, exclude.read_text()) == (0, "*.log\n.dispatch/\n"), (
        done.stderr
    )


def test_a_parent_not_named_dot_dispatch_is_refused_and_nothing_is_written(base):
    root = new_repo(base)
    exclude = root / ".git" / "info" / "exclude"
    before = exclude.read_bytes()
    given = str(root / "other" / "feat-a")

    done = run_script(base, given)

    assert (
        done.returncode,
        done.stdout,
        done.stderr,
        (root / "other").exists(),
        exclude.read_bytes(),
    ) == (2, "", "ledger dir must be under .dispatch/: %s\n" % given, False, before)


def test_a_dir_outside_a_work_tree_is_refused_and_nothing_is_written(base):
    plain = base / "plain"
    plain.mkdir()
    given = str(plain / ".dispatch" / "feat-a")

    done = run_script(base, given)

    assert (done.returncode, done.stdout, done.stderr, (plain / ".dispatch").exists()) == (
        2,
        "",
        "not in a git work tree: %s\n" % given,
        False,
    )


def test_a_bare_repository_is_not_a_work_tree(base):
    bare = base / "bare.git"
    bare.mkdir()
    RealGit(base).must(bare, "init", "-q", "--bare", "-b", "main")
    given = str(bare / ".dispatch" / "x")
    before = sorted(p.name for p in bare.iterdir())

    done = run_script(base, given)

    assert (
        done.returncode,
        done.stdout,
        done.stderr,
        sorted(p.name for p in bare.iterdir()),
    ) == (2, "", "not in a git work tree: %s\n" % given, before)


def test_a_dir_inside_the_git_dir_is_not_a_work_tree(base):
    root = new_repo(base)
    exclude = root / ".git" / "info" / "exclude"
    given = str(root / ".git" / ".dispatch" / "x")
    before = exclude.read_bytes()

    done = run_script(base, given)

    assert (
        done.returncode,
        done.stdout,
        done.stderr,
        (root / ".git" / ".dispatch").exists(),
        exclude.read_bytes(),
    ) == (2, "", "not in a git work tree: %s\n" % given, False, before)


def test_a_missing_parent_of_dot_dispatch_is_not_in_a_work_tree(base):
    given = str(base / "nosuch" / ".dispatch" / "feat-a")

    done = run_script(base, given)

    assert (done.returncode, done.stdout, done.stderr, (base / "nosuch").exists()) == (
        2,
        "",
        "not in a git work tree: %s\n" % given,
        False,
    )


def test_the_work_tree_is_not_checked_when_the_parent_is_not_dot_dispatch(base):
    plain = base / "plain"
    plain.mkdir()
    given = str(plain / "other" / "feat-a")

    done = run_script(base, given)

    assert (done.returncode, done.stdout, done.stderr) == (
        2,
        "",
        "ledger dir must be under .dispatch/: %s\n" % given,
    )


@pytest.mark.parametrize(
    "argv",
    [[], ["a", "b"], ["-x"], ["--help"]],
    ids=["no arguments", "two arguments", "an unknown option", "--help"],
)
def test_a_usage_error_is_reported_alone(base, argv):
    root = new_repo(base)

    done = run_script(root, *argv)

    assert (done.returncode, done.stdout, done.stderr) == (2, "", USAGE)
    assert not (root / ".dispatch").exists()
