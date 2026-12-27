"""bs-fmt on real git repositories, run in process with a fake formatter.

The fake turns the word "messy" into "tidy" and CRLF into LF, so a file
holding "messy" is one that is not formatted.
"""

from dataclasses import dataclass
from pathlib import Path

import pytest

from bs_checks.cli import main
from checks.repos import (
    MESSY,
    TIDY,
    commit,
    git,
    replace_with_link,
    tidy,
    write,
)

pytestmark = pytest.mark.slow

@dataclass(frozen=True)
class Run:
    status: int
    stderr: str
    files: dict


@pytest.fixture
def run(repo, capsys):
    """Run bs-fmt, then read back the named files of the repository."""

    def run_(*read, argv=(), ci=None, format_markdown=tidy):
        status = main(
            list(argv),
            environ={} if ci is None else {"CI": ci},
            format_markdown=format_markdown,
        )
        return Run(
            status,
            capsys.readouterr().err,
            {name: (repo / name).read_bytes().decode() for name in read},
        )

    return run_


def assert_file_refused(got, path, fact, files):
    assert got.stderr.startswith(f'Error: File "{path}" ')
    assert fact in got.stderr
    assert (got.status, got.files) == (1, files)


def not_formatted(*paths):
    return "".join(f'Error: File "{path}" is not formatted.\n' for path in paths)


def test_a_file_committed_on_the_branch_is_rewritten_without_a_commit(run):
    commit()
    git("switch", "-q", "-c", "work")
    commit(a=MESSY)
    head = git("rev-parse", "HEAD")

    got = run("a.md")

    assert (got, git("rev-parse", "HEAD")) == (
        Run(0, "", {"a.md": TIDY}),
        head,
    )


@pytest.mark.parametrize(
    "argv,ci,want",
    [
        pytest.param(
            [],
            None,
            Run(0, "", {"old.md": MESSY}),
            id="a run leaves a file the branch has not changed",
        ),
        pytest.param(
            ["--all"],
            None,
            Run(0, "", {"old.md": TIDY}),
            id="--all formats a file the branch has not changed",
        ),
        pytest.param(
            [],
            "true",
            Run(1, not_formatted("old.md"), {"old.md": MESSY}),
            id="CI reports every tracked file and writes nothing",
        ),
        pytest.param(
            ["--all"],
            "true",
            Run(1, not_formatted("old.md"), {"old.md": MESSY}),
            id="CI with --all writes nothing",
        ),
        pytest.param(
            [],
            "false",
            Run(1, not_formatted("old.md"), {"old.md": MESSY}),
            id="CI holding false counts as set",
        ),
        pytest.param(
            [],
            "0",
            Run(1, not_formatted("old.md"), {"old.md": MESSY}),
            id="CI holding 0 counts as set",
        ),
        pytest.param(
            [],
            "",
            Run(0, "", {"old.md": MESSY}),
            id="an empty CI counts as unset",
        ),
    ],
)
def test_a_run_takes_the_files_its_argument_and_ci_ask_for(run, argv, ci, want):
    commit(old=MESSY)
    git("switch", "-q", "-c", "work")

    assert run("old.md", argv=argv, ci=ci) == want


def test_a_file_changed_only_on_main_since_the_branch_left_is_left(run):
    commit(old=MESSY)
    git("switch", "-q", "-c", "work")
    git("switch", "-q", "main")
    commit(old="messy, changed on main\n")
    git("switch", "-q", "work")

    assert run("old.md") == Run(0, "", {"old.md": MESSY})


def test_origin_main_is_compared_with_when_there_is_no_local_main(run):
    commit(old=MESSY)
    git("update-ref", "refs/remotes/origin/main", "HEAD")
    git("switch", "-q", "-c", "work")
    git("branch", "-q", "-D", "main")
    commit(a=MESSY)

    got = run("a.md", "old.md")

    assert got == Run(0, "", {"a.md": TIDY, "old.md": MESSY})


def test_local_main_is_compared_with_before_origin_main(run):
    commit()
    git("update-ref", "refs/remotes/origin/main", "HEAD")
    commit(old=MESSY)
    git("switch", "-q", "-c", "work")

    assert run("old.md") == Run(0, "", {"old.md": MESSY})


def with_no_main():
    git("symbolic-ref", "HEAD", "refs/heads/trunk")


def with_a_main_that_shares_no_commit():
    commit()
    git("switch", "-q", "--orphan", "work")


@pytest.mark.parametrize(
    "arrange",
    [with_no_main, with_a_main_that_shares_no_commit],
    ids=[
        "with neither main nor origin/main the uncommitted files are taken",
        "with no commit shared with main the uncommitted files are taken",
    ],
)
def test_with_nothing_to_compare_with_uncommitted_files_are_taken(run, arrange):
    arrange()
    commit(old=MESSY, unstaged=TIDY)
    write("unstaged.md", MESSY)
    write("staged.md", MESSY)
    git("add", "staged.md")
    write("untracked.md", MESSY)

    got = run("old.md", "unstaged.md", "staged.md", "untracked.md")

    assert got == Run(
        0,
        "",
        {
            "old.md": MESSY,
            "unstaged.md": TIDY,
            "staged.md": TIDY,
            "untracked.md": TIDY,
        },
    )


def test_a_repository_with_no_commit_yet_has_its_files_formatted(run):
    write("staged.md", MESSY)
    git("add", "staged.md")
    write("untracked.md", MESSY)

    got = run("staged.md", "untracked.md")

    assert got == Run(0, "", {"staged.md": TIDY, "untracked.md": TIDY})


def test_an_untracked_file_that_git_ignores_is_left(run):
    write(".gitignore", "a.md\n")
    commit()
    write("a.md", MESSY)

    assert run("a.md") == Run(0, "", {"a.md": MESSY})


@pytest.mark.parametrize(
    "argv,ci",
    [(["--all"], None), ([], "true")],
    ids=[
        "--all neither formats nor reports an untracked file",
        "CI neither formats nor reports an untracked file",
    ],
)
def test_an_untracked_file_is_not_taken_with_all(run, argv, ci):
    commit()
    write("a.md", MESSY)

    assert run("a.md", argv=argv, ci=ci) == Run(0, "", {"a.md": MESSY})


@pytest.mark.parametrize(
    "argv",
    [[], ["--all"]],
    ids=[
        "a deleted file the branch changed is ignored",
        "a deleted tracked file is ignored with --all",
    ],
)
def test_a_deleted_tracked_file_is_ignored(run, argv):
    commit(gone=MESSY)
    Path("gone.md").unlink()

    assert run(argv=argv) == Run(0, "", {})


def test_a_symlink_to_a_markdown_file_is_left_alone(run, repo):
    write("../outside.md", MESSY)
    Path("link.md").symlink_to("../outside.md")

    got = run("../outside.md")

    assert (got, (repo / "link.md").is_symlink()) == (
        Run(0, "", {"../outside.md": MESSY}),
        True,
    )


def test_a_file_behind_a_directory_that_became_a_symlink_is_left_alone(run):
    write("../outside/a.md", MESSY)
    write("docs/a.md", TIDY)
    commit()
    git("switch", "-q", "-c", "work")
    replace_with_link("docs", "../outside")
    commit()

    got = run("../outside/a.md")

    assert got == Run(0, "", {"../outside/a.md": MESSY})


def test_a_file_whose_name_git_would_quote_is_formatted(run):
    write("caf\u00e9 notes.md", MESSY)

    got = run("caf\u00e9 notes.md")

    assert got == Run(0, "", {"caf\u00e9 notes.md": TIDY})


def test_ci_reports_each_unformatted_file_and_writes_nothing(run):
    commit(a=MESSY, b=TIDY, c=MESSY)

    got = run("a.md", "b.md", "c.md", ci="true")

    assert got == Run(
        1,
        not_formatted("a.md", "c.md"),
        {"a.md": MESSY, "b.md": TIDY, "c.md": MESSY},
    )


def test_ci_counts_a_crlf_file_as_not_formatted(run):
    commit(a="tidy\r\n")

    got = run("a.md", ci="true")

    assert got == Run(1, not_formatted("a.md"), {"a.md": "tidy\r\n"})


def test_a_run_from_a_subdirectory_takes_the_whole_repository(
    run, monkeypatch
):
    write("docs/a.md", MESSY)
    commit(b=MESSY)
    monkeypatch.chdir("docs")

    got = run("docs/a.md", "b.md", ci="true")

    assert got == Run(
        1,
        not_formatted("b.md", "docs/a.md"),
        {"docs/a.md": MESSY, "b.md": MESSY},
    )


def test_a_managed_block_is_left_as_it_is(run):
    block = "<!-- tool:notes -->\nmessy\n<!-- /tool:notes -->\n"
    write("a.md", block + MESSY)

    assert run("a.md") == Run(0, "", {"a.md": block + TIDY})


@pytest.mark.parametrize(
    "markers,named",
    [
        pytest.param(
            "<!-- tool:notes -->\n",
            "<!-- tool:notes -->",
            id="an opening with no closing stops only its own file",
        ),
        pytest.param(
            "<!-- /tool:notes -->\n",
            "<!-- /tool:notes -->",
            id="a closing with no opening stops only its own file",
        ),
        pytest.param(
            "<!-- tool:notes -->\n<!-- tool:notes -->\n<!-- /tool:notes -->\n",
            "<!-- tool:notes -->",
            id="two openings and one closing stop only their own file",
        ),
    ],
)
def test_a_broken_managed_block_stops_only_its_file(run, markers, named):
    write("a.md", MESSY + markers)
    write("b.md", MESSY)

    got = run("a.md", "b.md")

    assert_file_refused(
        got, "a.md", named, {"a.md": MESSY + markers, "b.md": TIDY}
    )


def refuse_bad(text):
    from bs_checks.markdown import FormatError

    if "bad" in text:
        raise FormatError("reason")
    return tidy(text)


def test_a_file_the_formatter_fails_on_stops_only_itself(run):
    write("a.md", "bad messy\n")
    write("b.md", MESSY)

    got = run("a.md", "b.md", format_markdown=refuse_bad)

    assert_file_refused(
        got, "a.md", "reason", {"a.md": "bad messy\n", "b.md": TIDY}
    )


def test_a_formatter_failure_that_forges_a_line_is_shown_escaped(run):
    from bs_checks.markdown import FormatError

    def refuse(text):
        raise FormatError('reason\nError: File "ok.md" is fine\x1b[2K\x1b[1A')

    write("a.md", TIDY)
    shown = r'reason\nError: File "ok.md" is fine\x1b[2K\x1b[1A'

    got = run(format_markdown=refuse)

    assert_file_refused(got, "a.md", shown, {})
    assert got.stderr.count("\n") == 1


def test_a_wrong_argument_changes_no_file(run):
    write("a.md", MESSY)

    got = run("a.md", argv=["--help"])

    assert got == Run(2, "usage: script/fmt [--all]\n", {"a.md": MESSY})


def test_outside_a_git_repository_a_run_exits_2(tmp_path, monkeypatch):
    monkeypatch.chdir(tmp_path)
    monkeypatch.setenv("GIT_CEILING_DIRECTORIES", str(tmp_path.parent))
    write("a.md", MESSY)

    status = main([], environ={}, format_markdown=tidy)

    assert (status, Path("a.md").read_text()) == (2, MESSY)


@pytest.mark.parametrize(
    "name,shown",
    [
        pytest.param(
            'a\nError: File "ok.md" is fine\x1b[2K\x1b[2J.md',
            r'a\nError: File "ok.md" is fine\x1b[2K\x1b[2J.md',
            id="a name that forges a line and erases it is shown escaped",
        ),
        pytest.param(
            "a\u202eb.md",
            r"a\u202eb.md",
            id="a right-to-left override in a name is shown escaped",
        ),
        pytest.param(
            "caf\u00e9 \u00e5.md",
            "caf\u00e9 \u00e5.md",
            id="a name with non-ASCII letters is shown as it is",
        ),
    ],
)
def test_a_reported_file_name_is_printable(run, name, shown):
    write(name, MESSY)
    commit()

    assert run(ci="true") == Run(1, not_formatted(shown), {})
