"""Black-box tests of what script/install refuses before it trusts the chain.

Black-box only, with no unit layer beneath it: the installer is a sh script
with no functions to call, so its one entry point is the command line. Each
case writes a release chain into the test's tmp dir, builds a repo stamped
at R1 without using the installer, runs the installer against the chain
through PROJECT_SETUP_RELEASES, and reads the repo back.

Seven groups, each with its own state. A relative PROJECT_SETUP_RELEASES is
resolved against the working directory once (an individual test). Release
names that could leave the chain, and block markers that are not exactly
one opening and one closing line, are refused with nothing written (one
table each, over the Refused state). A stamp release with control
characters is never echoed raw (an individual test). A PRIME.md that is a
directory is refused with the stamp left at its release (an individual
test). A managed file this user cannot write is refused before the walk (a
table). An edited script outranks a read-only PRIME.md in what is reported
(an individual test). Every write is checked before the first one happens,
so the stamp is not the only thing that keeps a refused install clean. That
the stamp is written last is proven in
test_install_fresh_scripts_blackbox.py, by an install whose copy of a script
fails midway.

A refusal prints a line holding "install:" or "refusing:", which every
refusal of the script does. A broken marker pair is one of the differences
the hash check names (it is a mismatch of that block's key), so its rows
expect the "refusing: these differ" output naming the key. The release
`evil` sits beside the chain root and its migrate writes a marker file
outside the repo; the decoy in the first group writes .beads/pwned.
"""

from dataclasses import dataclass, replace

import pytest

from project_setup import a
from project_setup.a.release_chain import (
    CLOSE_MARKER,
    OPEN_MARKER,
    OUTSIDE_MARKER,
    claude_block_of,
    context_of,
    decisions_of,
    prime_block_of,
)
from project_setup.a.repo import claude_md_around, prime_md_around
from project_setup.installer import run_install_on_chain
from project_setup.readback import migrated, refusal_keys, stamp_release, text_of

REFUSALS = ("install:", "refusing:")
DIFFER_HEADING = "refusing: these differ from release R1:"
PRIME_R1 = prime_md_around(prime_block_of("R1"))
CLAUDE_R1 = claude_md_around(claude_block_of("R1"))
AREAS = a.areas().with_area("api").with_area("web").text()


@dataclass(frozen=True)
class Refused:
    exit_code: int
    refusal_printed: bool
    differing: tuple
    stamp_release: str
    script_context: str
    migrated: object
    planted: tuple
    prime_md: str
    claude_md: str
    nothing_written_said: bool


def refused(**overrides):
    """A repo stamped at R1 after an install that refused: exit 1, nothing written, nothing run."""
    return replace(
        Refused(
            exit_code=1,
            refusal_printed=True,
            differing=(),
            stamp_release="R1",
            script_context=context_of("R1"),
            migrated=None,
            planted=(),
            prime_md=PRIME_R1,
            claude_md=CLAUDE_R1,
            nothing_written_said=False,
        ),
        **overrides,
    )


def planted(root):
    """The files an attacker's migration writes, outside the repo or in it, that exist."""
    return tuple(
        name
        for name, path in (
            (OUTSIDE_MARKER, root.parent / OUTSIDE_MARKER),
            ("pwned", root / ".beads" / "pwned"),
        )
        if path.exists()
    )


def observe(root, chain, *args):
    ran = run_install_on_chain(root, chain, "--areas", AREAS, *args)

    return Refused(
        exit_code=ran.exit_code,
        refusal_printed=any(phrase in ran.output for phrase in REFUSALS),
        differing=refusal_keys(ran.output, DIFFER_HEADING),
        stamp_release=stamp_release(root),
        script_context=text_of(root / "script" / "context"),
        migrated=migrated(root),
        planted=planted(root),
        prime_md=text_of(root / ".beads" / "PRIME.md"),
        claude_md=text_of(root / "CLAUDE.md"),
        nothing_written_said="nothing was written" in ran.output,
    )


@dataclass(frozen=True)
class Resolved:
    stamp_release: str
    migrated: object
    planted: tuple


@pytest.mark.slow
def test_a_relative_releases_path_is_resolved_against_the_working_directory_not_the_repo(
    tmp_path,
):
    chain = a.release_chain().with_migration("R2").build(tmp_path / "releases")
    root = a.repo().with_release_installed(chain, "R1").build(tmp_path / "repo")
    decoy = a.release_chain().with_migration_body(
        "R2", "mkdir -p .beads\necho x > .beads/pwned\n"
    )
    decoy.build(root / "releases")

    run_install_on_chain(root, "releases", "--areas", AREAS)

    assert Resolved(stamp_release(root), migrated(root), planted(root)) == Resolved(
        "R3", "R2\n", ()
    )


def outside_chain():
    return a.release_chain().with_migration("R2").with_outside_release()


REFUSED_NAMES = [
    pytest.param(
        outside_chain(),
        ("--release", "../evil"),
        id="--release names a dir beside the chain",
    ),
    pytest.param(outside_chain(), ("--release", "R2/."), id="--release holds a slash"),
    pytest.param(
        outside_chain().with_current("../evil"),
        (),
        id="releases/current names a dir beside the chain",
    ),
    pytest.param(
        outside_chain().with_parent("R3", "../evil"),
        (),
        id="a release.json from names a dir beside the chain",
        marks=pytest.mark.slow,
    ),
]


@pytest.mark.parametrize("builder, args", REFUSED_NAMES)
def test_a_release_name_that_could_leave_the_chain_is_refused_and_nothing_is_written(
    tmp_path, builder, args
):
    chain = builder.build(tmp_path / "releases")
    root = a.repo().with_release_installed(chain, "R1").build(tmp_path / "repo")

    got = observe(root, chain, *args)

    assert got == refused(nothing_written_said=True)


@dataclass(frozen=True)
class SpoofedStamp:
    exit_code: int
    escape_characters: int
    spoofed_lines: int
    stamp_release: str
    output: str


@pytest.mark.slow
def test_a_stamp_release_with_control_characters_is_never_echoed_raw(tmp_path):
    spoof = "\x1b[31mX\nspoof"
    chain = a.release_chain().build(tmp_path / "releases")
    root = a.repo().with_foreign_release_installed(spoof).build(tmp_path / "repo")

    ran = run_install_on_chain(root, chain, "--areas", AREAS)

    assert SpoofedStamp(
        ran.exit_code,
        ran.output.count("\x1b"),
        sum(1 for line in ran.output.splitlines() if line.startswith("spoof")),
        stamp_release(root),
        ran.output,
    ) == SpoofedStamp(
        1,
        0,
        0,
        spoof,
        "install: an unrecognised release is not on the chain to R3, refusing\n",
    )


BROKEN_PRIME = f"{OPEN_MARKER}\nmaintainer prime text\n"
BROKEN_CLAUDE = a.bd_init_claude_md() + f"\n{OPEN_MARKER}\nmaintainer claude text\n"
TWO_OPENINGS = (
    a.bd_init_claude_md()
    + f"\n{OPEN_MARKER}\nfirst\n{OPEN_MARKER}\nsecond\n{CLOSE_MARKER}\n"
)
REVERSED = (
    a.bd_init_claude_md() + f"\n{CLOSE_MARKER}\nmaintainer claude text\n{OPEN_MARKER}\n"
)
BROKEN_MARKERS = [
    pytest.param(
        ".beads/PRIME.md",
        BROKEN_PRIME,
        refused(prime_md=BROKEN_PRIME, differing=(".beads/PRIME.md#block",)),
        id="PRIME.md has no closing marker",
    ),
    pytest.param(
        "CLAUDE.md",
        BROKEN_CLAUDE,
        refused(claude_md=BROKEN_CLAUDE, differing=("CLAUDE.md#block",)),
        id="CLAUDE.md has no closing marker",
    ),
    pytest.param(
        "CLAUDE.md",
        TWO_OPENINGS,
        refused(claude_md=TWO_OPENINGS, differing=("CLAUDE.md#block",)),
        id="CLAUDE.md has two opening markers",
    ),
    pytest.param(
        "CLAUDE.md",
        REVERSED,
        refused(claude_md=REVERSED, differing=("CLAUDE.md#block",)),
        id="CLAUDE.md has its markers in reverse order",
    ),
]


@pytest.mark.slow
@pytest.mark.parametrize("relative, text, want", BROKEN_MARKERS)
def test_a_file_whose_markers_are_not_one_opening_then_one_closing_is_refused_before_any_write(
    tmp_path,
    relative,
    text,
    want,
):
    chain = (
        a.release_chain()
        .with_migration("R2")
        .with_migration("R3")
        .build(tmp_path / "releases")
    )
    root = (
        a.repo()
        .with_release_installed(chain, "R1")
        .with_file_text(relative, text)
        .build(tmp_path / "repo")
    )

    got = observe(root, chain)

    assert got == want


@pytest.mark.slow
def test_an_edited_script_and_a_read_only_prime_md_are_refused_as_edited_before_writability_is_checked(
    tmp_path,
):
    chain = a.release_chain().with_migration("R2").build(tmp_path / "releases")
    edited = context_of("R1") + "echo local\n"
    root = (
        a.repo()
        .with_release_installed(chain, "R1")
        .with_file_text("script/context", edited)
        .with_read_only_file(".beads/PRIME.md", PRIME_R1)
        .build(tmp_path / "repo")
    )

    got = observe(root, chain)

    assert got == refused(differing=("script/context",), script_context=edited)


@dataclass(frozen=True)
class FailedUpgrade:
    failed: bool
    stamp_release: str


@pytest.mark.slow
def test_a_prime_md_that_is_a_directory_is_refused_and_the_stamp_stays_at_its_release(
    tmp_path,
):
    chain = a.release_chain().build(tmp_path / "releases")
    root = (
        a.repo()
        .with_release_installed(chain, "R1")
        .with_directory(".beads/PRIME.md")
        .build(tmp_path / "repo")
    )

    ran = run_install_on_chain(root, chain, "--areas", AREAS)

    assert FailedUpgrade(ran.exit_code != 0, stamp_release(root)) == FailedUpgrade(
        True, "R1"
    )


READ_ONLY = [
    pytest.param(".beads/PRIME.md", PRIME_R1, id="PRIME.md cannot be written"),
    pytest.param(
        "script/context", context_of("R1"), id="script/context cannot be written"
    ),
    pytest.param(
        "script/decisions", decisions_of("R1"), id="script/decisions cannot be written"
    ),
]


@pytest.mark.slow
@pytest.mark.parametrize("relative, text", READ_ONLY)
def test_a_managed_file_this_user_cannot_write_is_refused_before_the_walk_and_nothing_runs(
    tmp_path, relative, text
):
    chain = a.release_chain().with_migration("R2").build(tmp_path / "releases")
    root = (
        a.repo()
        .with_release_installed(chain, "R1")
        .with_read_only_file(relative, text)
        .build(tmp_path / "repo")
    )

    got = observe(root, chain)

    assert got == refused(nothing_written_said=True)
