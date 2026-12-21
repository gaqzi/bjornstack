"""save-diff's pure functions, run on the script loaded by path, with no git.

Argument parsing, the summary line and the count of changed files are proven
here; the black-box file runs the script against real git for the diff it
writes, the order of its checks and every refusal.
"""

import pytest

from dispatch_scripts.script_shim import SAVE_DIFF_SCRIPT, load_script

SCRIPT = load_script(SAVE_DIFF_SCRIPT)


def test_the_usage_line_names_the_range_and_the_file():
    assert SCRIPT.USAGE == "usage: save-diff <from> <to> <file>"


def test_parse_args_returns_the_from_the_to_and_the_file():
    assert SCRIPT.parse_args(["B", "F", "p.diff"]) == ("B", "F", "p.diff")


@pytest.mark.parametrize(
    "argv",
    [
        [],
        ["B"],
        ["B", "F"],
        ["B", "F", "p.diff", "extra"],
        ["-x", "F", "p.diff"],
        ["B", "F", "-x"],
        ["--help"],
    ],
    ids=[
        "no arguments",
        "one argument",
        "two arguments",
        "four arguments",
        "an option as the from",
        "an option as the file",
        "a long option",
    ],
)
def test_parse_args_refuses_with_the_usage_line(argv):
    with pytest.raises(SCRIPT.Refusal) as refused:
        SCRIPT.parse_args(argv)

    assert str(refused.value) == SCRIPT.USAGE


@pytest.mark.parametrize(
    "count,line",
    [
        (0, "wrote p.diff: 0 files changed"),
        (1, "wrote p.diff: 1 files changed"),
        (2, "wrote p.diff: 2 files changed"),
    ],
    ids=["none", "one", "two"],
)
def test_summary_line_names_the_file_and_the_count(count, line):
    assert SCRIPT.summary_line("p.diff", count) == line


@pytest.mark.parametrize(
    "output,count",
    [
        ("", 0),
        ("a.txt\n", 1),
        ("a.txt\nb.txt\n", 2),
        ("a.txt\nb.txt", 2),
        ("dir/a.txt\ndir/b.txt\nc.txt\n", 3),
    ],
    ids=[
        "empty output",
        "one line",
        "two lines",
        "no trailing newline",
        "paths with directories",
    ],
)
def test_count_files_is_the_number_of_lines(output, count):
    assert SCRIPT.count_files(output) == count
