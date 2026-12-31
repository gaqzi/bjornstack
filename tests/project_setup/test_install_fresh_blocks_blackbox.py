"""Black-box tests of script/install on a fresh repo whose PRIME.md or CLAUDE.md already holds the marker line.

Black-box only, with no unit layer beneath it: the installer is a sh script
with no functions to call, so its one entry point is the command line. Each
case builds a bd init repo with no stamp, puts an opening marker line in
.beads/PRIME.md or CLAUDE.md, runs the installer against the real shipped
release, and reads the repo back as one Blocks state.

On an unstamped repo a file holding exactly one well-formed pair (opening
line, then closing line) has that block replaced by the release's, and the
file ends with one marker pair around the release's body, the text around it
kept. A file that holds either marker line or a NUL byte without being
exactly that pair (two openings, a closing before the opening, an opening
with no closing, a closing with no opening, a NUL byte) refuses the install
before anything is written. Both files get the same rows, so the rule is
proven as one check over two keys.

The release's own blocks are read from the shipped release: those files are
the oracle the replaced block is compared against.
"""

from dataclasses import dataclass, replace

import pytest

from project_setup import a
from project_setup.a.release_chain import (
    CURRENT_CLOSE_MARKER as CLOSE_MARKER,
    CURRENT_OPEN_MARKER as OPEN_MARKER,
    marked_as_current as marked,
)
from project_setup.installer import install_with_areas
from project_setup.readback import block_between_markers, lines_equal, text_of
from project_setup.scripts import release_dir

RELEASE_FILES = release_dir() / "files"
PRIME, CLAUDE = ".beads/PRIME.md", "CLAUDE.md"
SHIPPED_BLOCKS = {
    PRIME: (RELEASE_FILES / "PRIME.md.block").read_text(),
    CLAUDE: (RELEASE_FILES / "CLAUDE.md.block").read_text(),
}
OLD_BODY = "Old foreign block body.\n"
ABOVE, BELOW = "Maintainer text above.\n", "Maintainer text below.\n"
NOTHING_WRITTEN = "; nothing was written"


@dataclass(frozen=True)
class Blocks:
    exit_code: int
    refused_with_install_line: bool
    open_markers: int
    close_markers: int
    block_is_the_releases: bool
    old_body_kept: bool
    above_kept: bool
    below_kept: bool
    file_unchanged: bool
    script_context: bool
    areas_file: bool
    stamp_file: bool


def blocks(**overrides):
    """A fresh repo after an install that replaced the one block in the file: one pair, the release's body."""
    return replace(
        Blocks(
            exit_code=0,
            refused_with_install_line=False,
            open_markers=1,
            close_markers=1,
            block_is_the_releases=True,
            old_body_kept=False,
            above_kept=True,
            below_kept=True,
            file_unchanged=False,
            script_context=True,
            areas_file=True,
            stamp_file=True,
        ),
        **overrides,
    )


def refused(**overrides):
    """A fresh repo after an install that refused the file's markers: nothing written, the file as it was."""
    return blocks(
        exit_code=1,
        refused_with_install_line=True,
        block_is_the_releases=False,
        old_body_kept=True,
        file_unchanged=True,
        script_context=False,
        areas_file=False,
        stamp_file=False,
        **overrides,
    )


def around(key, text):
    """The file as the maintainer had it: text between ABOVE and BELOW, in PRIME.md or after bd init's CLAUDE.md."""
    if key == PRIME:
        return ABOVE + text + BELOW
    return a.bd_init_claude_md() + ABOVE + text + BELOW


def observe(root, key):
    before = text_of(root / key)

    ran = install_with_areas(root)

    after = text_of(root / key)
    return Blocks(
        exit_code=ran.exit_code,
        refused_with_install_line=any(
            line.startswith("install:") and line.endswith(NOTHING_WRITTEN)
            for line in ran.output.splitlines()
        ),
        open_markers=lines_equal(after, OPEN_MARKER),
        close_markers=lines_equal(after, CLOSE_MARKER),
        block_is_the_releases=block_between_markers(after) == SHIPPED_BLOCKS[key],
        old_body_kept="Old foreign block body." in after,
        above_kept=ABOVE in after,
        below_kept=BELOW in after,
        file_unchanged=after == before,
        script_context=(root / "script" / "context").exists(),
        areas_file=(root / ".bjornstack" / "project-areas.json").exists(),
        stamp_file=(root / ".bjornstack" / "project-setup.json").exists(),
    )


@pytest.mark.slow
def test_a_prime_md_holding_one_well_formed_block_has_it_replaced_with_the_releases_and_its_text_kept(
    tmp_path,
):
    root = (
        a.repo()
        .with_file_text(PRIME, around(PRIME, marked(OLD_BODY)))
        .build(tmp_path / "repo")
    )

    got = observe(root, PRIME)

    assert got == blocks()


@pytest.mark.slow
def test_a_claude_md_holding_one_well_formed_block_has_it_replaced_with_the_releases_and_its_text_kept(
    tmp_path,
):
    root = (
        a.repo()
        .with_file_text(CLAUDE, around(CLAUDE, marked(OLD_BODY)))
        .build(tmp_path / "repo")
    )

    got = observe(root, CLAUDE)

    assert got == blocks()


MALFORMED = {
    "two openings": (
        f"{OPEN_MARKER}\n{OLD_BODY}{OPEN_MARKER}\n{OLD_BODY}{CLOSE_MARKER}\n",
        2,
        1,
    ),
    "a closing before the opening": (
        f"{CLOSE_MARKER}\n{OLD_BODY}{OPEN_MARKER}\n{OLD_BODY}",
        1,
        1,
    ),
    "an opening without a closing": (f"{OPEN_MARKER}\n{OLD_BODY}", 1, 0),
    "a closing without an opening": (f"{OLD_BODY}{CLOSE_MARKER}\n", 0, 1),
    "a NUL byte inside one pair": (
        f"{OPEN_MARKER}\n{OLD_BODY}\x00\n{CLOSE_MARKER}\n",
        1,
        1,
    ),
    "a NUL byte and no marker": (f"{OLD_BODY}\x00\n", 0, 0),
}
# over 50 ms alone; the other rows are not marked slow
SLOW_ROWS = {"a NUL byte and no marker"}


def malformed_rows():
    for key in (PRIME, CLAUDE):
        for name, (text, opens, closes) in MALFORMED.items():
            yield pytest.param(
                key,
                text,
                refused(open_markers=opens, close_markers=closes),
                id=f"{key} with {name}",
                marks=pytest.mark.slow if name in SLOW_ROWS else (),
            )


@pytest.mark.parametrize("key, text, want", malformed_rows())
def test_a_malformed_or_duplicated_pair_refuses_the_install_and_writes_nothing(
    tmp_path, key, text, want
):
    root = a.repo().with_file_text(key, around(key, text)).build(tmp_path / "repo")

    got = observe(root, key)

    assert got == want
