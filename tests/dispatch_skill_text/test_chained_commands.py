from pathlib import Path

import pytest

from dispatch_skill_text.chained_commands import chained_commands

SKILL = Path(__file__).parents[2] / "plugin" / "skills" / "dispatch" / "SKILL.md"

# The paragraph under test is always on line 5.
PREFIX = ["# Dispatch", "", "Some prose.", ""]


def text_with(*lines):
    return "\n".join(PREFIX + list(lines)) + "\n"


def with_span(span):
    return text_with(f"Run `{span}` now.")


OUTLINE_ROWS = [
    ("git merge --ff-only S && git log -1", "&&"),
    ("cd .claude/worktrees/feat", "cd"),
    ("git diff B F > .dispatch/x/review.diff", ">"),
    ("git log --oneline | tail -1", "|"),
    ("<this skill's dir>/script/run-suite C L 'true'; ls", ";"),
    ("echo '.dispatch/' >> .git/info/exclude", ">>"),
]

SENTENCE = "no `cd`, `;`, `&&`, `|` or `-C`"


@pytest.mark.parametrize("span, token", OUTLINE_ROWS)
def test_a_command_span_with_a_chain_fails_naming_line_and_token(span, token):
    got = chained_commands(with_span(span))

    assert got == [f"SKILL.md:5: {token} in `{span}`"]


def skill_with_appended(line):
    lines = SKILL.read_text().splitlines()
    return "\n".join(lines + ["", line]) + "\n", len(lines) + 2


@pytest.mark.parametrize("span, token", OUTLINE_ROWS)
def test_a_chain_appended_to_the_real_skill_fails_on_its_line(span, token):
    text, line_number = skill_with_appended(f"Run `{span}` now.")

    got = chained_commands(text)

    assert got == [f"SKILL.md:{line_number}: {token} in `{span}`"]


def test_the_token_sentence_appended_to_the_real_skill_passes():
    text, _ = skill_with_appended(SENTENCE)

    got = chained_commands(text)

    assert got == []


def test_a_span_naming_a_token_as_a_word_passes():
    got = chained_commands(text_with("no `cd`, `;`, `&&`, `|` or `-C`"))

    assert got == []


def test_every_failure_is_listed_not_only_the_first():
    got = chained_commands(
        text_with(
            "Run `git merge S && git log -1` now.",
            "",
            "Then `cd .claude/worktrees/feat`.",
        )
    )

    assert got == [
        "SKILL.md:5: && in `git merge S && git log -1`",
        "SKILL.md:7: cd in `cd .claude/worktrees/feat`",
    ]


@pytest.mark.parametrize(
    "span",
    [
        "bash a.sh && ls",
        "sh a.sh && ls",
        "echo a && ls",
        "read a && ls",
        "nix develop && ls",
        "NAME=value git log && ls",
        "<this skill's dir>/script/save-diff B F && ls",
        "/opt/skill/script/save-diff B F && ls",
    ],
)
def test_a_span_starting_with_a_command_word_or_script_path_is_checked(span):
    got = chained_commands(with_span(span))

    assert got == [f"SKILL.md:5: && in `{span}`"]


@pytest.mark.parametrize(
    "span",
    [
        "ls a && b",
        "grep a | b",
        "/opt/skill/save-diff B F && ls",
        "<branch> && ls",
    ],
)
def test_a_span_that_is_not_a_command_span_is_unchecked(span):
    got = chained_commands(with_span(span))

    assert got == []


def test_a_placeholder_apostrophe_opens_no_quote():
    got = chained_commands(with_span("<this skill's dir>/script/save-diff B F"))

    assert got == []


def test_a_gt_ending_a_placeholder_passes():
    got = chained_commands(with_span("git merge --ff-only <branch>"))

    assert got == []


def test_a_span_that_is_cd_alone_passes():
    got = chained_commands(with_span("cd"))

    assert got == []


@pytest.mark.parametrize(
    "span",
    [
        "git log --grep 'a; b | c'",
        "<this skill's dir>/script/run-suite C L '<test command>'",
    ],
)
def test_semicolon_and_pipe_inside_single_quotes_pass(span):
    got = chained_commands(with_span(span))

    assert got == []


def test_an_inline_span_wrapped_across_lines_is_one_span_on_its_start_line():
    got = chained_commands(text_with("Run `git merge S", "&& git log -1` now."))

    assert got == ["SKILL.md:5: && in `git merge S && git log -1`"]


def test_fenced_block_lines_are_checked_per_line():
    got = chained_commands(
        text_with(
            "```",
            "git merge S",
            "ls | wc -l",
            "git log -1 | tail -1",
            "```",
        )
    )

    assert got == ["SKILL.md:8: | in `git log -1 | tail -1`"]


def test_dispatch_skill_text_has_no_chained_command():
    got = chained_commands(SKILL.read_text())

    assert got == [], "\n".join(got)
