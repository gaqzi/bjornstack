"""bs-fmt refusing files that are too long, on real git repositories.

Run in process. The markdown formatter is a fake, and a project's own
formatters are real shell scripts.
"""

from dataclasses import dataclass
from pathlib import Path

import pytest

from bs_checks.cli import main
from checks.repos import (
    commit,
    formatter,
    git,
    replace_with_link,
    tidy,
    write,
)
from checks.test_size import ADVICE

pytestmark = pytest.mark.slow


def lines(count):
    """Text of count lines, no two alike, so that git can follow a rename."""
    return "".join(f"{number}\n" for number in range(count))


def refused(path, count, up_from=None):
    grown = "" if up_from is None else f", up from {up_from} on main"
    return f'Error: File "{path}" has {count} lines{grown}.\n{ADVICE}\n'


def lengthen(text):
    """A fake markdown formatter that turns the line "messy" into three."""
    return text.replace("messy\n", "tidy\ntidy\ntidy\n")


@dataclass(frozen=True)
class Run:
    status: int
    stderr: str


PASSED = Run(0, "")


@pytest.fixture
def run(repo, capfd):
    def run_(argv=(), ci=None, format_markdown=tidy):
        status = main(
            list(argv),
            environ={} if ci is None else {"CI": ci},
            format_markdown=format_markdown,
        )
        return Run(status, capfd.readouterr().err)

    return run_


def branch_off_main_with(files):
    """Commit each name's text on main, then switch to a new branch."""
    for name, text in files.items():
        write(name, text)
    commit()
    git("switch", "-q", "-c", "work")


def test_growth_committed_on_the_branch_is_refused_without_ci(run):
    branch_off_main_with({"big.txt": lines(1990)})
    write("big.txt", lines(2050))
    commit()

    assert run() == Run(1, refused("big.txt", "2,050", up_from="1,990"))


@pytest.mark.parametrize(
    "argv,ci",
    [([], None), (["--all"], None), ([], "true")],
    ids=[
        "an untracked long file main does not have is refused",
        "--all refuses an untracked long file main does not have",
        "CI refuses an untracked long file main does not have",
    ],
)
def test_an_untracked_file_main_does_not_have_is_refused(run, argv, ci):
    commit()
    write("big.txt", lines(2001))

    assert run(argv=argv, ci=ci) == Run(1, refused("big.txt", "2,001"))


@pytest.mark.parametrize(
    "now,want",
    [
        pytest.param(
            2100,
            PASSED,
            id="a renamed file that kept its length passes",
        ),
        pytest.param(
            2101,
            Run(1, refused("new.txt", "2,101", up_from="2,100")),
            id="a renamed file that grew is refused against its old self",
        ),
    ],
)
def test_a_renamed_file_is_compared_with_its_old_self(run, now, want):
    branch_off_main_with({"old.txt": lines(2100)})
    git("mv", "old.txt", "new.txt")
    write("new.txt", lines(now))
    commit()

    assert run(ci="true") == want


@pytest.mark.parametrize(
    "on_branch",
    [
        pytest.param(
            lines(2100),
            id="a file unchanged on the branch that main has cut passes",
        ),
        pytest.param(
            lines(2099) + "edited\n",
            id="a file edited at the same length that main has cut passes",
        ),
    ],
)
def test_the_comparison_is_with_where_the_branch_left_main(run, on_branch):
    branch_off_main_with({"big.txt": lines(2100)})
    git("switch", "-q", "main")
    write("big.txt", lines(1500))
    commit()
    git("switch", "-q", "work")
    write("big.txt", on_branch)

    assert run(ci="true") == PASSED


def test_origin_main_is_compared_with_when_there_is_no_local_main(run):
    branch_off_main_with({"big.txt": lines(2100)})
    git("update-ref", "refs/remotes/origin/main", "HEAD")
    git("branch", "-q", "-D", "main")
    write("big.txt", lines(2101))
    commit()

    assert run() == Run(1, refused("big.txt", "2,101", up_from="2,100"))


def test_on_main_itself_the_comparison_is_with_head(run):
    write("big.txt", lines(2100))
    commit()
    write("big.txt", lines(2101))

    assert run() == Run(1, refused("big.txt", "2,101", up_from="2,100"))


@pytest.mark.parametrize(
    "argv,ci",
    [([], None), (["--all"], None), ([], "true")],
    ids=[
        "a long file the branch has not changed is not counted",
        "--all does not count a long file the branch has not changed",
        "CI does not count a long file the branch has not changed",
    ],
)
def test_a_long_file_the_branch_has_not_changed_passes(run, argv, ci):
    branch_off_main_with({"old.txt": lines(2001)})

    assert run(argv=argv, ci=ci) == PASSED


def test_ignored_and_deleted_files_and_symlinks_are_not_counted(run):
    write(".gitignore", "ignored.txt\n")
    branch_off_main_with({"gone.txt": lines(2001)})
    write("gone.txt", lines(2002))
    commit()
    Path("gone.txt").unlink()
    write("ignored.txt", lines(2001))
    write("../outside.txt", lines(2001))
    Path("link.txt").symlink_to("../outside.txt")

    assert run() == PASSED


def test_a_long_file_behind_a_symlinked_directory_is_not_counted(run):
    write("../outside/big.txt", lines(2001))
    branch_off_main_with({"docs/big.txt": lines(1)})
    replace_with_link("docs", "../outside")
    commit()

    assert run() == PASSED


def test_a_long_lock_file_is_not_refused(run):
    commit()
    write("web/package-lock.json", lines(2001))

    assert run() == PASSED


def test_a_file_the_markdown_formatter_makes_too_long_is_refused(run):
    commit()
    write("big.md", lines(1998) + "messy\n")

    got = run(format_markdown=lengthen)

    assert got == Run(1, refused("big.md", "2,001"))


@pytest.mark.parametrize(
    "name,on_fmt",
    [
        pytest.param(
            "old.md",
            "",
            id="--all counts a file the markdown formatter made too long",
        ),
        pytest.param(
            "old.txt",
            "printf 'a\\nb\\n' >> old.txt",
            id="--all counts a file a project's formatter made too long",
        ),
    ],
)
def test_the_files_counted_are_read_after_the_formatters(run, name, on_fmt):
    formatter("own", on_fmt=on_fmt)
    branch_off_main_with({name: lines(1998) + "messy\n"})

    got = run(argv=["--all"], format_markdown=lengthen)

    assert got == Run(1, refused(name, "2,001", up_from="1,999"))


def test_a_failed_formatter_does_not_stop_each_long_file_being_refused(run):
    formatter("own", on_fmt="exit 1")
    commit()
    write("a.txt", lines(2001))
    write("b.txt", lines(2002))

    assert run() == Run(
        1,
        "Error: script/fmt.d/own failed\n"
        + refused("a.txt", "2,001")
        + refused("b.txt", "2,002"),
    )


def with_neither_main_nor_origin_main():
    git("symbolic-ref", "HEAD", "refs/heads/trunk")
    write("kept.txt", lines(2001))
    commit()


def with_a_main_that_shares_no_commit():
    write("kept.txt", lines(2100))
    commit()
    git("switch", "-q", "--orphan", "work")
    write("kept.txt", lines(2001))
    commit()


def with_no_commit_yet():
    write("kept.txt", lines(2001))
    git("add", "kept.txt")


@pytest.mark.parametrize(
    "arrange,ci",
    [
        (with_neither_main_nor_origin_main, None),
        (with_a_main_that_shares_no_commit, "true"),
        (with_no_commit_yet, None),
    ],
    ids=[
        "with neither main nor origin/main every long file is refused",
        "with no commit shared with main CI refuses every long file",
        "with no commit yet every long file is refused",
    ],
)
def test_with_nothing_to_compare_with_every_long_file_is_refused(
    run, arrange, ci
):
    arrange()
    write("new.txt", lines(2001))

    assert run(ci=ci) == Run(
        1, refused("kept.txt", "2,001") + refused("new.txt", "2,001")
    )


def test_a_file_that_cannot_be_read_is_reported_and_the_rest_counted(run):
    commit()
    write("a.txt", "text\n")
    Path("a.txt").chmod(0)
    write("b.txt", lines(2001))

    assert run() == Run(
        1,
        'Error: File "a.txt" could not be read: Permission denied.\n'
        + refused("b.txt", "2,001"),
    )


def test_a_git_failure_after_the_formatters_ran_exits_1(run):
    formatter("own", on_fmt="echo broken > .git/index")
    commit()

    got = run()

    assert got.stderr.startswith("Error: git ")
    assert "index" in got.stderr
    assert got.status == 1


HOSTILE = "big\n\x1b[2J.txt"
HOSTILE_SHOWN = r"big\n\x1b[2J.txt"


def test_a_refused_file_name_is_shown_escaped(run):
    commit()
    write(HOSTILE, lines(2001))

    assert run() == Run(1, refused(HOSTILE_SHOWN, "2,001"))


def test_a_git_failure_that_names_a_file_shows_it_escaped(run):
    branch_off_main_with({HOSTILE: lines(2100)})
    blob = git("rev-parse", f"main:{HOSTILE}").strip()
    write(HOSTILE, lines(2101))
    commit()
    # Without its object on main the old file cannot be read.
    Path(".git/objects", blob[:2], blob[2:]).unlink()

    got = run()

    assert_one_printable_line(got.stderr, "Error: git ", HOSTILE_SHOWN)
    assert got.status == 1


def assert_one_printable_line(stderr, start, fact):
    assert stderr.startswith(start), stderr
    assert fact in stderr
    assert stderr.removesuffix("\n").isprintable(), repr(stderr)
