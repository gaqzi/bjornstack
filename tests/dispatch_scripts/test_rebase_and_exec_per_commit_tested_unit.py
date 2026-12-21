"""rebase-and-exec-per-commit's --tested option, as pure functions with no git.

The five scenarios and the refusals run the real script in
test_rebase_and_exec_per_commit_tested_black_box.py; the option's parsing, the
changed-commit rule and the two new summary lines are rows here.
"""

import subprocess

import pytest

from dispatch_scripts.script_shim import REBASE_SCRIPT, load_script

SCRIPT = load_script(REBASE_SCRIPT)
USAGE = (
    "usage: rebase-and-exec-per-commit [--worktree <path>] [--log <file>] "
    "[--tested <head>] <onto> <command>"
)


@pytest.mark.parametrize(
    "argv,expected",
    [
        (["--tested", "h", "main", "true"], (None, None, "h", "main", "true")),
        (
            ["--worktree", "w", "--tested", "h", "--log", "l", "main", "true"],
            ("w", "l", "h", "main", "true"),
        ),
        (
            ["--log", "l", "--worktree", "w", "--tested", "h", "main", "true"],
            ("w", "l", "h", "main", "true"),
        ),
    ],
    ids=["tested alone", "tested between the others", "tested last"],
)
def test_parse_args_returns_the_tested_head(argv, expected):
    assert SCRIPT.parse_args(argv) == expected


@pytest.mark.parametrize(
    "argv",
    [
        ["--tested"],
        ["--tested", "main", "true"],
        ["main", "true", "--tested"],
        ["--tested", "a", "--tested", "b", "main", "true"],
        ["main", "true", "--tested", "h"],
    ],
    ids=[
        "tested without a value",
        "tested taking the onto as its value",
        "tested after the positionals, without a value",
        "tested repeated",
        "tested after the positionals",
    ],
)
def test_parse_args_refuses_a_bad_tested_with_the_usage_line(argv):
    with pytest.raises(SCRIPT.Refusal) as refused:
        SCRIPT.parse_args(argv)

    assert str(refused.value) == USAGE


@pytest.mark.parametrize(
    "before,after,tested,new_head,expected",
    [
        (["a", "b"], ["a", "b"], "h1", "h1", "nothing"),
        (["a", "b"], ["a", "b"], "h1", "h2", "head"),
        ([], [], "h1", "h1", "nothing"),
        (["a", "b"], ["a", "c"], "h1", "h1", "each"),
        (["a", "b"], ["a", "c"], "h1", "h2", "each"),
        (["a", "b"], ["b", "a"], "h1", "h2", "each"),
        (["a", "b"], ["a"], "h1", "h2", "each"),
        (["a"], ["a", "b"], "h1", "h2", "each"),
        (None, ["a"], "h1", "h1", "each"),
        (["a"], None, "h1", "h1", "each"),
        (None, None, "h1", "h2", "each"),
    ],
    ids=[
        "same ids and head unmoved",
        "same ids and head moved",
        "no commits and head unmoved",
        "the last differs, head unmoved",
        "the last differs, head moved",
        "same ids in another order",
        "fewer after",
        "more after",
        "ids before unknown",
        "ids after unknown",
        "ids unknown on both sides",
    ],
)
def test_replay_choice(before, after, tested, new_head, expected):
    assert SCRIPT.replay_choice(before, after, tested, new_head) == expected


REV_LIST = ("rev-list", "--reverse", "a..b")
DIFF_TREE = (
    "diff-tree", "--stdin", "-p", "--root", "--full-index", "--no-color",
    "--no-ext-diff", "--no-textconv", "--no-relative",
)
PATCH_ID = ("patch-id", "--verbatim")
FED_BY = {DIFF_TREE: REV_LIST, PATCH_ID: DIFF_TREE}


def stub_git(monkeypatch, responses):
    """Replace SCRIPT.git; a call whose full arguments have no response fails the test.

    A call that pipes gets the output of the call it must read from as input.
    """

    def fake(*args, env=None, input=None):
        if args not in responses:
            pytest.fail("unexpected git call %r" % (args,))
        if args in FED_BY:
            fed = responses[FED_BY[args]][1]
            assert input == fed, "expected %r to be given the output of %r" % (
                args, FED_BY[args],
            )
        code, out = responses[args]
        return subprocess.CompletedProcess(["git", *args], code, out, "")

    monkeypatch.setattr(SCRIPT, "git", fake)


OK = {
    REV_LIST: (0, "c1\nc2\n"),
    DIFF_TREE: (0, "patch text"),
    PATCH_ID: (0, "i1 c1\ni2 c2\n"),
}


@pytest.mark.parametrize(
    "overrides,expected",
    [
        ({}, ["i1", "i2"]),
        (
            {REV_LIST: (0, ""), DIFF_TREE: (0, ""), PATCH_ID: (0, "")},
            [],
        ),
        ({REV_LIST: (128, "")}, None),
        ({DIFF_TREE: (128, "patch text")}, None),
        ({PATCH_ID: (1, "i1 c1\ni2 c2\n")}, None),
        ({PATCH_ID: (0, "i1 c1\n")}, None),
        ({PATCH_ID: (0, "i1 c1\ni2 c2\ni3 c9\n")}, None),
    ],
    ids=[
        "an id for each commit, oldest first",
        "an empty range",
        "rev-list fails",
        "the diff command fails",
        "patch-id fails",
        "a commit with no id",
        "an id naming a commit outside the range",
    ],
)
def test_patch_ids(monkeypatch, overrides, expected):
    stub_git(monkeypatch, {**OK, **overrides})

    assert SCRIPT.patch_ids("a..b") == expected


@pytest.mark.parametrize(
    "values,expected",
    [
        ({}, "passed 2 commits of S onto main; log /l/out.log"),
        (
            {"ran": "each"},
            "passed 2 commits of S onto main; log /l/out.log",
        ),
        (
            {"ran": "nothing"},
            "ran nothing: S at abc123 already on main; log /l/out.log",
        ),
        (
            {"ran": "head", "new_head": "def456"},
            "passed on head def456 of S onto main; log /l/out.log",
        ),
    ],
    ids=["default", "each", "nothing", "head"],
)
def test_summary_line_for_a_pass_by_what_ran(values, expected):
    got = SCRIPT.summary_line(
        0, branch="S", head="abc123", onto="main", log="/l/out.log", count=2, **values
    )

    assert got == expected


@pytest.mark.parametrize(
    "code,extra,expected",
    [
        (
            1,
            {"subject": "probe b", "commit": "c0ffee"},
            "failed on 'probe b' (c0ffee); S kept at abc123; log /l/out.log",
        ),
        (
            3,
            {"subject": "probe a"},
            "stopped on 'probe a' (conflict or other failure); "
            "S kept at abc123; log /l/out.log",
        ),
    ],
    ids=["failed", "stopped"],
)
def test_summary_line_for_other_codes_is_the_same_whatever_ran(code, extra, expected):
    got = SCRIPT.summary_line(
        code,
        branch="S",
        head="abc123",
        onto="main",
        log="/l/out.log",
        ran="head",
        new_head="def456",
        **extra,
    )

    assert got == expected
