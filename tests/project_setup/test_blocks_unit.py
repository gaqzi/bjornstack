"""Static unit tests of the two shipped convention blocks.

Static: these read PRIME.md.block and CLAUDE.md.block from the current
release and start no process. They prove the rules each convention block
must satisfy. The shipped file is the proof for each rule;
the one pure function with a branch (which lines count as the CLAUDE.md
block's lines) also has a test over an inline literal.
"""

import re
from dataclasses import dataclass

import pytest

from project_setup.scripts import release_dir


def prime_text():
    return (release_dir() / "files" / "PRIME.md.block").read_text()


def claude_text():
    return (release_dir() / "files" / "CLAUDE.md.block").read_text()


def claude_lines(text):
    """The non-empty lines after the heading line."""
    return [line for line in text.split("\n")[1:] if line]


@dataclass(frozen=True)
class PrimeBlock:
    headings: list
    fewer_than_80_lines: bool
    area_lines_marked_read_only: int
    commit_decisions_mentions: int


def prime_block(text):
    lines = text.split("\n")
    area_lines = [line for line in lines if "script/context --area <area>" in line]
    return PrimeBlock(
        headings=[line for line in lines if line.startswith("## ")],
        fewer_than_80_lines=text.count("\n") < 80,
        area_lines_marked_read_only=len(
            [line for line in area_lines if "read-only" in line]
        ),
        commit_decisions_mentions=" ".join(text.split()).count(
            "commit `docs/decisions.md`"
        ),
    )


@dataclass(frozen=True)
class ClaudeBlock:
    first_line: str
    headings: int
    lines_after_heading: int


def claude_block(text):
    return ClaudeBlock(
        first_line=text.split("\n")[0],
        headings=len([line for line in text.split("\n") if line.startswith("## ")]),
        lines_after_heading=len(claude_lines(text)),
    )


@dataclass(frozen=True)
class ClaudeWords:
    at_least_one: int
    lines_with_the_word_commit: int
    lines_naming_release_stamp_or_sha: int


def claude_words(text):
    lines = text.split("\n")
    return ClaudeWords(
        at_least_one=len([line for line in lines if "at least one" in line]),
        lines_with_the_word_commit=len(
            [line for line in lines if re.search(r"\bcommit\b", line, re.IGNORECASE)]
        ),
        lines_naming_release_stamp_or_sha=len(
            [
                line
                for line in lines
                if re.search("release|stamp|sha", line, re.IGNORECASE)
            ]
        ),
    )


def test_claude_lines_skip_blank_lines_after_the_heading():
    got = claude_lines("## H\n\nfirst\n\nsecond\n")

    assert got == ["first", "second"]


def test_the_prime_block_has_its_sections_size_and_read_only_area_line():
    got = prime_block(prime_text())

    assert got == PrimeBlock(
        headings=[
            "## Starting work",
            "## Where things go",
            "## Beads",
            "## Memories",
            "## Landing and pushing",
            "## Ending a session",
        ],
        fewer_than_80_lines=True,
        area_lines_marked_read_only=1,
        commit_decisions_mentions=0,
    )


def prime_section(text, heading):
    """The whitespace-normalised text between heading and the next "## "."""
    after = text.split(heading + "\n", 1)[1]
    return " ".join(re.split(r"^## ", after, maxsplit=1, flags=re.MULTILINE)[0].split())


@pytest.mark.parametrize(
    "heading, needle",
    [
        pytest.param(
            "## Where things go",
            "Unfinished work of your bead, or a cost that will come back (a flaky test, a rule that misled you): a bead.",
            id="routing files the bead's unfinished work and a cost that will come back",
        ),
        pytest.param(
            "## Where things go",
            "A one-off: fix it now if quick and in scope, else name it in the handoff.",
            id="routing fixes or hands off a one-off",
        ),
        pytest.param(
            "## Where things go",
            "An idea the human wants kept, with no settled acceptance: a bead labelled `triage`.",
            id="routing labels only an idea the human wants kept triage",
        ),
        pytest.param(
            "## Where things go",
            "Landed work that only the human's use can confirm: leave its bead open, with the label `awaiting-use` and a note line `To try: <what to do and see>`. When the human says it works, take the label off and close it.",
            id="routing keeps work only the human can confirm open as awaiting-use",
        ),
        pytest.param(
            "## Where things go",
            "A bead to postpone: set what brings it back in bd, never only in a note.",
            id="routing has bd, not a note, bring a postponed bead back",
        ),
        pytest.param(
            "## Where things go",
            "`bd dep add <id> --blocked-by <blocker>`, `<id>` open and unassigned (`bd undefer` if deferred undated).",
            id="routing opens a bead it blocks, or it never returns",
        ),
        pytest.param(
            "## Where things go",
            "Another bead here, or one you file for another repo, a release or the human's second look (postponed too if it must wait):",
            id="routing gives a step bd cannot see a local bead",
        ),
        pytest.param(
            "## Where things go",
            "a decision bead, or a rule in CLAUDE.md or `.claude/rules/` when every session needs it",
            id="routing sends a chosen rule every session needs to the rules",
        ),
        pytest.param(
            "## Where things go",
            "Only the human makes these: propose one, never record it unasked.",
            id="routing has a decision and a rule proposed, never recorded unasked",
        ),
        pytest.param(
            "## Where things go",
            "A correction of how you worked is not one.",
            id="routing rules a correction out as a memory",
        ),
        pytest.param(
            "## Beads",
            ".beads/workflow-project-areas.json",
            id="beads names the areas file",
        ),
        pytest.param(
            "## Beads",
            "Before creating any bead, check each `area:` label",
            id="beads checks the area of every bead",
        ),
        pytest.param(
            "## Beads",
            "with no file, no check",
            id="beads says no file, no check",
        ),
        pytest.param(
            "## Beads",
            "show the human a proposed entry (key, loads, rules, dirs). After a yes, add it to the file, then file the bead; on a no, ask which existing area fits.",
            id="beads proposes an unknown area and files the bead after the answer",
        ),
        pytest.param(
            "## Beads",
            '--append-notes "what we learned"',
            id="beads appends to notes, since bd refuses to overwrite them",
        ),
        pytest.param(
            "## Memories",
            "End one that will stop being true with `Delete when: <condition>`.",
            id="memories asks for the condition that ends one",
        ),
        pytest.param(
            "## Memories",
            "Never use the harness's auto-memory.",
            id="memories rules out the auto-memory",
        ),
        pytest.param(
            "## Landing and pushing",
            "The project's instructions, its CLAUDE.md files and the user's own words this session, decide both.",
            id="landing and pushing defers to the project's instructions",
        ),
        pytest.param(
            "## Landing and pushing",
            "is the go-ahead each time it applies: do not confirm it again",
            id="landing and pushing takes a standing instruction as the go-ahead",
        ),
        pytest.param(
            "## Landing and pushing",
            "Commit on a branch made for the work without asking, unless they say otherwise.",
            id="landing and pushing lets a work branch commit without asking",
        ),
        pytest.param(
            "## Landing and pushing",
            "Land on the main branch, or commit on it, only on a go-ahead.",
            id="landing and pushing lands when the human asks",
        ),
        pytest.param(
            "## Landing and pushing",
            "Push only on a go-ahead. Never ask to push or propose it, even where a push needs approval, unless they say to ask.",
            id="landing and pushing neither pushes nor asks to by default",
        ),
        pytest.param(
            "## Landing and pushing",
            "A go-ahead to push covers `git push` and, once it succeeds, `bd dolt push`",
            id="landing and pushing pushes beads with git",
        ),
        pytest.param(
            "## Ending a session",
            "what is not landed or pushed",
            id="ending a session names what is not landed or pushed",
        ),
    ],
)
def test_the_prime_block_section_holds_what_it_is_for(heading, needle):
    got = prime_section(prime_text(), heading)

    assert needle in got


def test_the_claude_block_is_its_heading_and_three_lines():
    got = claude_block(claude_text())

    assert got == ClaudeBlock("## BEADS WITH DECISIONS", 1, 3)


@pytest.mark.parametrize(
    "line, needle",
    [
        pytest.param(
            1, "script/context <id> --claim", id="line 1 names the claim form"
        ),
        pytest.param(
            1, "script/context --area <area>", id="line 1 names the area form"
        ),
        pytest.param(1, "decisions", id="line 1 says decisions for the area form"),
        pytest.param(
            2, ".beads/workflow-project-areas.json", id="line 2 names the areas file"
        ),
        pytest.param(3, "script/decisions", id="line 3 names the decisions script"),
        pytest.param(3, "docs/decisions.md", id="line 3 names the decisions file"),
    ],
)
def test_the_claude_block_line_holds_what_it_is_for(line, needle):
    got = needle in claude_lines(claude_text())[line - 1]

    assert got is True


def test_the_claude_block_says_at_least_one_and_never_commit_release_stamp_or_sha():
    got = claude_words(claude_text())

    assert got == ClaudeWords(1, 0, 0)
