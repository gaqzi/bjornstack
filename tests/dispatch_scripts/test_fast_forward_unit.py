"""fast-forward's pure functions, run on the script loaded by path, with no git.

Argument parsing, the commit-hash check and the summary line per outcome are
proven here; the black-box file runs the script against real git for the
ordering of its checks and every refusal.
"""

import pytest

from dispatch_scripts.script_shim import FAST_FORWARD_SCRIPT, load_script

SCRIPT = load_script(FAST_FORWARD_SCRIPT)
SHA1 = "0123456789abcdef0123456789abcdef01234567"
SHA256 = "0123456789abcdef" * 4


def test_the_usage_line_names_both_arguments_and_the_optional_expect():
    assert (
        SCRIPT.USAGE == "usage: fast-forward <checkout> <branch> [--expect <head>]"
    )


@pytest.mark.parametrize(
    "argv,expected",
    [
        (["c", "s"], ("c", "s", None)),
        (["c", "s", "--expect", SHA1], ("c", "s", SHA1)),
        (["--expect", SHA1, "c", "s"], ("c", "s", SHA1)),
        (["c", "--expect", SHA1, "s"], ("c", "s", SHA1)),
        (["c", "s", "--expect", "not-a-hash"], ("c", "s", "not-a-hash")),
    ],
    ids=[
        "the two positionals",
        "--expect after them",
        "--expect before them",
        "--expect between them",
        "a value that is no hash, which parsing leaves to the input check",
    ],
)
def test_parse_args_returns_the_checkout_the_branch_and_the_expected_head(
    argv, expected
):
    assert SCRIPT.parse_args(argv) == expected


@pytest.mark.parametrize(
    "argv",
    [
        [],
        ["c"],
        ["c", "s", "extra"],
        ["c", "s", "-x"],
        ["--help"],
        ["c", "s", "--expect"],
        ["--expect"],
        ["--expect", SHA1, "c"],
        ["c", "s", "--expect", SHA1, "--expect", SHA1],
    ],
    ids=[
        "no arguments",
        "one argument",
        "three positionals",
        "an unknown option",
        "a long unknown option",
        "--expect missing its value",
        "--expect alone",
        "--expect and one positional",
        "--expect given twice",
    ],
)
def test_parse_args_refuses_with_the_usage_line(argv):
    with pytest.raises(SCRIPT.Refusal) as refused:
        SCRIPT.parse_args(argv)

    assert str(refused.value) == SCRIPT.USAGE


@pytest.mark.parametrize(
    "text,expected",
    [
        (SHA1, True),
        (SHA1.upper(), True),
        (SHA256, True),
        (SHA1[:39], False),
        (SHA1 + "a", False),
        (SHA256[:63], False),
        (SHA256 + "a", False),
        (SHA1[:-1] + "g", False),
        (SHA1 + "\n", False),
        (" " + SHA1, False),
        ("", False),
        ("main", False),
        ("HEAD", False),
    ],
    ids=[
        "40 lowercase hex",
        "40 uppercase hex",
        "64 hex",
        "39 hex, one short",
        "41 hex, one over",
        "63 hex, one short",
        "65 hex, one over",
        "a non-hex letter",
        "a trailing newline",
        "a leading space",
        "empty",
        "a branch name",
        "a revision name",
    ],
)
def test_is_commit_hash_takes_only_a_full_length_hex_string(text, expected):
    assert SCRIPT.is_commit_hash(text) is expected


@pytest.mark.parametrize(
    "outcome,line",
    [
        ("merged", "merged story into main at H1"),
        ("already", "main already at H1"),
        ("expected", "kept main at H1: expected H0"),
        ("not_ahead", "kept main at H1: story is not ahead of it"),
        ("refused", "kept main at H1: git refused the merge"),
    ],
    ids=["merged", "already", "expected", "not ahead", "refused"],
)
def test_summary_line_is_one_line_per_outcome(outcome, line):
    assert (
        SCRIPT.summary_line(
            outcome, target="main", head="H1", source="story", expected="H0"
        )
        == line
    )
