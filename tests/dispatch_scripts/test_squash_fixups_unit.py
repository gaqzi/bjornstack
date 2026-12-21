"""squash-fixups' pure functions, run on the script loaded by path, with no git.

Argument parsing, which subjects count as fixups and the summary line per
exit code are proven here; the black-box file runs the script against real git.
"""

import pytest

from dispatch_scripts.script_shim import SQUASH_SCRIPT, load_script

SCRIPT = load_script(SQUASH_SCRIPT)


def test_the_usage_line_names_both_arguments():
    assert SCRIPT.USAGE == "usage: squash-fixups <worktree> <base>"


def test_parse_args_returns_the_worktree_and_the_base():
    assert SCRIPT.parse_args(["w", "main"]) == ("w", "main")


@pytest.mark.parametrize(
    "argv",
    [
        [],
        ["w"],
        ["w", "main", "extra"],
        ["-x", "main"],
        ["w", "-x"],
        ["--help"],
    ],
    ids=[
        "no arguments",
        "one argument",
        "three arguments",
        "an option as the worktree",
        "an option as the base",
        "a long option",
    ],
)
def test_parse_args_refuses_with_the_usage_line(argv):
    with pytest.raises(SCRIPT.Refusal) as refused:
        SCRIPT.parse_args(argv)

    assert str(refused.value) == SCRIPT.USAGE


@pytest.mark.parametrize(
    "subject,expected",
    [
        ("fixup! add parser", True),
        ("squash! add parser", True),
        ("amend! add parser", True),
        ("fixup! ", True),
        ("add parser", False),
        ("", False),
        ("fixup!add parser", False),
        ("fixup!", False),
        ("fixup add parser", False),
        ("Fixup! add parser", False),
        (" fixup! add parser", False),
        ("refixup! add parser", False),
        ("add parser (fixup! later)", False),
    ],
    ids=[
        "fixup!",
        "squash!",
        "amend!",
        "the prefix alone with its space",
        "an ordinary subject",
        "an empty subject",
        "no space after the bang",
        "no space and no text",
        "no bang",
        "capitalised",
        "leading space",
        "a longer first word",
        "the prefix in the middle",
    ],
)
def test_is_fixup_subject_matches_only_the_three_prefixes_with_their_space(
    subject, expected
):
    assert SCRIPT.is_fixup_subject(subject) is expected


@pytest.mark.parametrize(
    "subjects,expected",
    [
        ([], 0),
        (["add parser", "add lexer"], 0),
        (["add parser", "fixup! add parser"], 1),
        (["fixup! a", "squash! b", "amend! c", "add d"], 3),
    ],
    ids=["none", "no fixups", "one", "all three kinds"],
)
def test_count_fixups_counts_the_fixup_subjects(subjects, expected):
    assert SCRIPT.count_fixups(iter(subjects)) == expected


@pytest.mark.parametrize(
    "code,values,expected",
    [
        (0, {"fixups": 0}, "no fixups on F; head abc123"),
        (
            0,
            {"fixups": 1, "squashed": 1},
            "squashed 1 fixups on F onto main; head abc123",
        ),
        (
            0,
            {"fixups": 1, "squashed": 0, "left": 1},
            "squashed 0 fixups on F onto main; head abc123; 1 fixup! commits left",
        ),
        (
            0,
            {"fixups": 3, "squashed": 2, "left": 1},
            "squashed 2 fixups on F onto main; head abc123; 1 fixup! commits left",
        ),
        (
            3,
            {"subject": "fixup! add parser", "fixups": 1},
            "stopped on 'fixup! add parser' (conflict or other failure); F kept at abc123",
        ),
        (
            3,
            {"fixups": 1},
            "stopped (conflict or other failure); F kept at abc123",
        ),
        (130, {"fixups": 1}, "interrupted by signal 2; F kept at abc123"),
        (143, {"fixups": 1}, "interrupted by signal 15; F kept at abc123"),
    ],
    ids=[
        "no fixups before the run",
        "all fixups squashed",
        "the only fixup left",
        "some left",
        "stopped on a commit",
        "stopped with no commit being applied",
        "SIGINT",
        "SIGTERM",
    ],
)
def test_summary_line_for_each_exit_code(code, values, expected):
    got = SCRIPT.summary_line(code, branch="F", head="abc123", base="main", **values)

    assert got == expected
