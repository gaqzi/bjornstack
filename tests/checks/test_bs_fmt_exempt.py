"""bs-fmt leaving alone the files .bjornstack/checks.toml lists.

Run in process on real git repositories. The markdown formatter is the fake
in repos.py, and a project's own formatters are real shell scripts.
"""

from dataclasses import dataclass
from pathlib import Path

import pytest

from bs_checks.cli import main
from checks.repos import (
    MESSY,
    TIDY,
    commit,
    formatter,
    git,
    replace_with_link,
    tidy,
    write,
)
from checks.test_bs_fmt_size import lines, refused

pytestmark = pytest.mark.slow

LIST = ".bjornstack/checks.toml"
BIG = "data/run/big.md"
NOT_FORMATTED = f'Error: File "{BIG}" is not formatted.\n'
TOO_LONG = refused(BIG, "2,001")
# 2,001 lines, the last one unformatted.
LONG_AND_MESSY = lines(2000) + MESSY


def exempt(path, checks):
    """Write the list, with one entry; checks is the TOML list's inside."""
    write(
        LIST,
        f'[[exempt]]\npath = "{path}"\nchecks = [{checks}]\n'
        'why = "recorded output"\n',
    )


@dataclass(frozen=True)
class Run:
    status: int
    stderr: str


PASSED = Run(0, "")


@pytest.fixture
def run(repo, capfd):
    def run_(ci=None):
        status = main(
            [],
            environ={} if ci is None else {"CI": ci},
            format_markdown=tidy,
        )
        return Run(status, capfd.readouterr().err)

    return run_


def commit_on_a_branch(name, text):
    """Commit the working tree on main, then name's text on a new branch."""
    commit()
    git("switch", "-q", "-c", "work")
    write(name, text)
    commit()


@pytest.mark.parametrize(
    "path,checks,want",
    [
        pytest.param(
            BIG,
            '"size"',
            Run(1, NOT_FORMATTED),
            id="a file listed for size is reported by the markdown check only",
        ),
        pytest.param(
            BIG,
            '"markdown"',
            Run(1, TOO_LONG),
            id="a file listed for markdown is reported by the size check only",
        ),
        pytest.param(
            BIG,
            '"markdown", "size"',
            PASSED,
            id="a file listed for both checks is reported by neither",
        ),
        pytest.param(
            "data/*",
            '"markdown", "size"',
            Run(1, NOT_FORMATTED + TOO_LONG),
            id="an entry whose path matches no file leaves both checks on",
        ),
    ],
)
def test_a_listed_file_is_skipped_only_by_the_checks_it_names(
    run, path, checks, want
):
    exempt(path, checks)
    commit_on_a_branch(BIG, LONG_AND_MESSY)

    assert run(ci="true") == want


def test_a_listed_file_is_not_rewritten_but_a_projects_formatter_gets_it(
    run, repo
):
    exempt(BIG, '"markdown", "size"')
    formatter("own", types="md")
    commit()
    write(BIG, LONG_AND_MESSY)

    got = run()

    calls = (repo.parent / "calls").read_text()
    assert (got, Path(BIG).read_text(), calls) == (
        PASSED,
        LONG_AND_MESSY,
        f"own|fmt|{BIG}|\n",
    )


def test_a_listed_file_is_not_rewritten_through_a_symlinked_directory(run):
    exempt("vendor/**", '"markdown"')
    write("vendor/a.md", MESSY)
    write("docs/a.md", TIDY)
    commit()
    git("switch", "-q", "-c", "work")
    replace_with_link("docs", "vendor")
    commit()

    got = run()

    assert (got, Path("vendor/a.md").read_text()) == (PASSED, MESSY)


def test_from_a_subfolder_the_list_is_read_from_the_root(run, monkeypatch):
    exempt(BIG, '"markdown", "size"')
    commit_on_a_branch(BIG, LONG_AND_MESSY)
    monkeypatch.chdir("data/run")

    assert run(ci="true") == PASSED


def assert_list_mistakes(stderr, *facts):
    """Each line of stderr is about the list and holds its fact, in turn."""
    start = f'Error: File "{LIST}" '
    got = stderr.splitlines()
    assert len(got) == len(facts), stderr
    for line, fact in zip(got, facts, strict=True):
        assert line.startswith(start), line
        assert fact in line.removeprefix(start), line


def test_a_broken_list_stops_the_run_with_each_mistake_on_its_line(run):
    write(LIST, '[[exempt]]\npath = "a.md"\nchecks = ["sise"]\n')
    write("a.md", MESSY)

    got = run()

    assert (got.status, Path("a.md").read_text()) == (2, MESSY)
    assert_list_mistakes(got.stderr, "sise", "why")


def test_unknown_keys_and_check_names_are_shown_escaped(run):
    # TOML reads these escapes as a newline and an erase-screen sequence.
    odd = r"\n\u001b[2J"
    write(
        LIST,
        f'"top{odd}" = 1\n[[exempt]]\npath = "a.md"\n"key{odd}" = 1\n'
        f'checks = ["check{odd}"]\nwhy = "recorded output"\n',
    )

    got = run()

    assert got.status == 2
    assert_list_mistakes(
        got.stderr, r"top\n\x1b[2J", r"key\n\x1b[2J", r"check\n\x1b[2J"
    )


def a_directory():
    Path(LIST).mkdir(parents=True)


def a_file_with_no_read_permission():
    exempt("a.md", '"markdown"')
    Path(LIST).chmod(0)


@pytest.mark.parametrize(
    "arrange,reason",
    [
        pytest.param(
            a_directory,
            "Is a directory",
            id="a list that is a directory stops the run",
        ),
        pytest.param(
            a_file_with_no_read_permission,
            "Permission denied",
            id="a list with no read permission stops the run",
        ),
    ],
)
def test_a_list_that_cannot_be_read_stops_the_run(run, arrange, reason):
    arrange()
    write("a.md", MESSY)

    got = run()

    assert (got, Path("a.md").read_text()) == (
        Run(2, f'Error: File "{LIST}" could not be read: {reason}.\n'),
        MESSY,
    )
