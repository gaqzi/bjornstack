"""Black-box tests of how script/install merges its block into CLAUDE.md.

Black-box only, with no unit layer beneath it: the merge is an awk program
inside an sh script, so there is no function to call; the installer is run
as a subprocess against a repo built in tmp_path.

The release's CLAUDE.md block is read from the shipped files/CLAUDE.md.block,
the oracle the merged block is compared against.

One row per CLAUDE.md the install starts from. The first test is the
invariant (an old section with another section after it); the table holds
the other starting points. Each state reads the seed back before the
install, so a seed that did not take shows in the diff, not as a pass.
"""

from dataclasses import dataclass, replace

import pytest

from project_setup import a
from project_setup.a.beads_init import BEADS_BEGIN, beads_section
from project_setup.a.release_chain import (
    CURRENT_CLOSE_MARKER as CLOSE_MARKER,
    CURRENT_OPEN_MARKER as OPEN_MARKER,
)
from project_setup.installer import install_with_areas
from project_setup.readback import (
    block_between_markers,
    lines_equal,
    lines_holding,
    text_of,
)
from project_setup.scripts import release_dir

pytestmark = pytest.mark.slow

SHIPPED_BLOCK = (release_dir() / "files" / "CLAUDE.md.block").read_text()
OLD_HEADING = "## BEADS WITH DECISIONS"
ANCHORS = (
    ("beads", lambda line: line.startswith(BEADS_BEGIN)),
    ("block", lambda line: line == OPEN_MARKER),
    ("build", lambda line: line == "## Build"),
)


def anchor_order(text):
    """Names of the anchor lines found in text, in the order they appear."""
    found = [
        (number, name)
        for number, line in enumerate((text or "").splitlines())
        for name, is_anchor in ANCHORS
        if is_anchor(line)
    ]
    return tuple(name for _, name in sorted(found))


@dataclass(frozen=True)
class Merged:
    beads_headings_before: int
    old_headings_before: int
    old_text_before: int
    build_before: int
    build_text_before: int
    exit_code: int
    old_text: int
    build: int
    build_text: int
    old_headings: int
    open_markers: int
    close_markers: int
    block_is_the_releases: bool
    beads_section_unchanged: bool
    anchor_order: tuple


def merged(**overrides):
    return replace(
        Merged(
            beads_headings_before=1,
            old_headings_before=1,
            old_text_before=1,
            build_before=1,
            build_text_before=1,
            exit_code=0,
            old_text=0,
            build=1,
            build_text=1,
            old_headings=1,
            open_markers=1,
            close_markers=1,
            block_is_the_releases=True,
            beads_section_unchanged=True,
            anchor_order=("beads", "block", "build"),
        ),
        **overrides,
    )


def install_and_observe(root, start):
    start.build(root)
    before = text_of(root / "CLAUDE.md")

    ran = install_with_areas(root)

    after = text_of(root / "CLAUDE.md")
    return Merged(
        beads_headings_before=lines_equal(
            beads_section(before), "## Beads Issue Tracker"
        ),
        old_headings_before=lines_equal(before, OLD_HEADING),
        old_text_before=lines_holding(before, "Old text."),
        build_before=lines_equal(before, "## Build"),
        build_text_before=lines_holding(before, "Build with make."),
        exit_code=ran.exit_code,
        old_text=lines_holding(after, "Old text."),
        build=lines_equal(after, "## Build"),
        build_text=lines_holding(after, "Build with make."),
        old_headings=lines_equal(after, OLD_HEADING),
        open_markers=lines_equal(after, OPEN_MARKER),
        close_markers=lines_equal(after, CLOSE_MARKER),
        block_is_the_releases=block_between_markers(after) == SHIPPED_BLOCK,
        beads_section_unchanged=beads_section(after) == beads_section(before),
        anchor_order=anchor_order(after),
    )


def test_a_section_with_another_section_after_it_is_replaced_and_the_other_kept(
    tmp_path,
):
    start = a.repo().with_claude_md(a.claude_md().old_section_in_middle().build())

    got = install_and_observe(tmp_path / "repo", start)

    assert got == merged()


ROWS = [
    pytest.param(
        a.repo().with_claude_md(a.claude_md().old_section_last().build()),
        merged(
            build_before=0,
            build_text_before=0,
            build=0,
            build_text=0,
            anchor_order=("beads", "block"),
        ),
        id="a section that is last in the file is replaced",
    ),
    pytest.param(
        a.repo().with_claude_md(a.claude_md().only_build_section().build()),
        merged(
            old_headings_before=0,
            old_text_before=0,
            anchor_order=("beads", "build", "block"),
        ),
        id="without a section the block is appended and the other section kept",
    ),
    pytest.param(
        a.repo().with_claude_md(
            a.claude_md().old_section_just_before_beads_markers().build()
        ),
        merged(
            build_before=0,
            build_text_before=0,
            build=0,
            build_text=0,
            anchor_order=("block", "beads"),
        ),
        id="a section just before bd init's markers is replaced and bd's lines kept",
    ),
    pytest.param(
        a.repo().with_claude_md(
            a.claude_md().old_section_with_fenced_code_block().build()
        ),
        merged(),
        id="a section holding a fenced code block with a # line is replaced whole",
    ),
    pytest.param(
        a.repo().without_claude_md(),
        merged(
            beads_headings_before=0,
            old_headings_before=0,
            old_text_before=0,
            build_before=0,
            build_text_before=0,
            build=0,
            build_text=0,
            anchor_order=("block",),
        ),
        id="a repo without CLAUDE.md gets one holding the block",
    ),
]


@pytest.mark.parametrize("start, want", ROWS)
def test_the_install_merges_the_block_into_the_claude_md_it_finds(
    tmp_path, start, want
):
    got = install_and_observe(tmp_path / "repo", start)

    assert got == want
