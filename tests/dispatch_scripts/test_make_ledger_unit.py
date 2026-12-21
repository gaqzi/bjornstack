"""make-ledger's pure functions, run on the script loaded by path, with no git.

Argument parsing, the summary line and the exclude-file text edits are proven
here; the black-box file runs the script against real git for the directory,
the exclude file, the refusals and their order.
"""

import pytest

from dispatch_scripts.script_shim import MAKE_LEDGER_SCRIPT, load_script

SCRIPT = load_script(MAKE_LEDGER_SCRIPT)


def test_the_usage_line_names_the_ledger_dir():
    assert SCRIPT.USAGE == "usage: make-ledger <ledger dir>"


def test_parse_args_returns_the_ledger_dir():
    assert SCRIPT.parse_args(["R/.dispatch/feat-a"]) == "R/.dispatch/feat-a"


@pytest.mark.parametrize(
    "argv",
    [
        [],
        ["R/.dispatch/a", "R/.dispatch/b"],
        ["-x"],
        ["--help"],
    ],
    ids=["no arguments", "two arguments", "an option", "a long option"],
)
def test_parse_args_refuses_with_the_usage_line(argv):
    with pytest.raises(SCRIPT.Refusal) as refused:
        SCRIPT.parse_args(argv)

    assert str(refused.value) == SCRIPT.USAGE


@pytest.mark.parametrize(
    "added,line",
    [
        (
            True,
            "ledger R/.dispatch/feat-a; .dispatch/ added to /r/.git/info/exclude",
        ),
        (
            False,
            "ledger R/.dispatch/feat-a; .dispatch/ already in /r/.git/info/exclude",
        ),
    ],
    ids=["added", "already in"],
)
def test_summary_line_names_the_ledger_and_whether_the_line_was_added(added, line):
    got = SCRIPT.summary_line("R/.dispatch/feat-a", "/r/.git/info/exclude", added)

    assert got == line


@pytest.mark.parametrize(
    "text,present",
    [
        ("", False),
        (".dispatch/\n", True),
        (".dispatch/", True),
        ("# comment\n.dispatch/\nbuild/\n", True),
        ("/.dispatch/\n", False),
        (".dispatch\n", False),
        (".dispatch/x\n", False),
        ("x.dispatch/\n", False),
    ],
    ids=[
        "empty text",
        "the line",
        "the line without a newline",
        "the line among others",
        "a leading slash",
        "no trailing slash",
        "a longer path",
        "a longer name",
    ],
)
def test_has_ignore_line_counts_only_the_exact_line(text, present):
    assert SCRIPT.has_ignore_line(text) is present


@pytest.mark.parametrize(
    "text,want",
    [
        ("", ".dispatch/\n"),
        ("build/\n", "build/\n.dispatch/\n"),
        ("build/", "build/\n.dispatch/\n"),
    ],
    ids=["empty text", "a trailing newline", "no trailing newline"],
)
def test_with_ignore_line_appends_the_line_on_its_own_line(text, want):
    assert SCRIPT.with_ignore_line(text) == want
