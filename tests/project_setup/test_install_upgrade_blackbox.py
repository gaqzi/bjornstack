"""Black-box tests of script/install on a repo stamped at an older release.

Black-box only, with no unit layer beneath it: the installer is a sh script
with no functions to call, so its one entry point is the command line.
Each case writes a three-release chain (R1, R2, R3, current R3) into the
test's tmp dir, builds a repo stamped at one release of it without using
the installer, runs the installer against the chain through
PROJECT_SETUP_RELEASES, and reads the repo back as one Upgrade.

Six scenarios, so six individual tests and no table. The default state
is the first scenario (two releases behind, both migrations run); the
others override what differs. Two migrations that remove PRIME.md or
CLAUDE.md pin that the install still writes the block and stamps. The last,
`install --release` on an unstamped repo, shares the Upgrade state, so it
lives here. The failure cases blank `notes`: the story does not say whether
a refused run prints release notes.
"""

import json
from dataclasses import dataclass, replace

import pytest

from project_setup import a
from project_setup.a.release_chain import (
    OPEN_MARKER,
    claude_block_of,
    context_of,
    note_of,
    prime_block_of,
)
from project_setup.a.repo import FOREIGN_CONTEXT, INSTALLED_AREAS
from project_setup.installer import API_AND_WEB_AREAS, run_install_on_chain
from project_setup.readback import (
    block_between_markers,
    lines_equal,
    migrated,
    stamp_release,
    text_of,
)

pytestmark = pytest.mark.slow

UPDATED = "updated from release R1 to R3"
OFF_CHAIN = "release X is not on the chain to R3"
MIGRATION_FAILED = "migration R3 failed, still at release R1"
INSTALLED_R2 = "installed release R2"
PHRASES = (UPDATED, OFF_CHAIN, MIGRATION_FAILED)
NOTES = tuple(note_of(name) for name in ("R1", "R2", "R3"))


@dataclass(frozen=True)
class Upgrade:
    exit_code: int
    starts_with_update: bool
    starts_with_install: bool
    holds: tuple
    notes: tuple
    migrated: object
    stamp_release: str
    script_context: str
    prime_blocks: int
    prime_body: str
    claude_blocks: int
    claude_body: str
    areas_file: object


def upgrade(**overrides):
    """Two releases behind, both migrations run: the state after the first scenario."""
    return replace(
        Upgrade(
            exit_code=0,
            starts_with_update=True,
            starts_with_install=False,
            holds=(UPDATED,),
            notes=(note_of("R2"), note_of("R3")),
            migrated="R2\nR3\n",
            stamp_release="R3",
            script_context=context_of("R3"),
            prime_blocks=1,
            prime_body=prime_block_of("R3"),
            claude_blocks=1,
            claude_body=claude_block_of("R3"),
            areas_file=json.loads(INSTALLED_AREAS),
        ),
        **overrides,
    )


def parsed(text):
    """The installer pretty-prints the areas file, so compare it as JSON, not as text."""
    return None if text is None else json.loads(text)


def observe(root, chain_root, *args):
    ran = run_install_on_chain(root, chain_root, *args)

    prime = text_of(root / ".beads" / "PRIME.md")
    claude = text_of(root / "CLAUDE.md")
    return Upgrade(
        exit_code=ran.exit_code,
        starts_with_update=ran.output.startswith(UPDATED),
        starts_with_install=ran.output.startswith(INSTALLED_R2),
        holds=tuple(phrase for phrase in PHRASES if phrase in ran.output),
        notes=tuple(
            sorted((n for n in NOTES if n in ran.output), key=ran.output.index)
        ),
        migrated=migrated(root),
        stamp_release=stamp_release(root),
        script_context=text_of(root / "script" / "context"),
        prime_blocks=lines_equal(prime, OPEN_MARKER),
        prime_body=block_between_markers(prime),
        claude_blocks=lines_equal(claude, OPEN_MARKER),
        claude_body=block_between_markers(claude),
        areas_file=parsed(text_of(root / ".beads" / "workflow-project-areas.json")),
    )


def test_a_repo_two_releases_behind_is_migrated_in_order_and_brought_to_current(
    tmp_path,
):
    chain = (
        a.release_chain()
        .with_migration("R2")
        .with_migration("R3")
        .build(tmp_path / "releases")
    )
    root = a.repo().with_release_installed(chain, "R1").build(tmp_path / "repo")
    with_ops = a.areas().with_area("api").with_area("web").with_area("ops").text()

    got = observe(root, chain, "--areas", with_ops)

    assert got == upgrade()


def test_a_migration_that_removes_prime_md_still_ends_with_the_block_written_and_the_repo_stamped(
    tmp_path,
):
    chain = (
        a.release_chain()
        .with_migration_body("R2", "rm .beads/PRIME.md\n")
        .build(tmp_path / "releases")
    )
    root = a.repo().with_release_installed(chain, "R1").build(tmp_path / "repo")

    got = observe(root, chain, "--areas", API_AND_WEB_AREAS)

    assert got == upgrade(migrated=None)


def test_a_migration_that_removes_claude_md_still_ends_with_the_block_written_and_the_repo_stamped(
    tmp_path,
):
    chain = (
        a.release_chain()
        .with_migration_body("R2", "rm CLAUDE.md\n")
        .build(tmp_path / "releases")
    )
    root = a.repo().with_release_installed(chain, "R1").build(tmp_path / "repo")

    got = observe(root, chain, "--areas", API_AND_WEB_AREAS)

    assert got == upgrade(migrated=None)


def test_a_stamp_off_the_chain_is_refused_and_nothing_is_written(tmp_path):
    chain = (
        a.release_chain()
        .with_migration("R2")
        .with_migration("R3")
        .build(tmp_path / "releases")
    )
    root = a.repo().with_foreign_release_installed("X").build(tmp_path / "repo")

    got = observe(root, chain, "--areas", API_AND_WEB_AREAS)

    assert replace(got, notes=()) == upgrade(
        exit_code=1,
        starts_with_update=False,
        holds=(OFF_CHAIN,),
        notes=(),
        migrated=None,
        stamp_release="X",
        script_context=FOREIGN_CONTEXT,
        prime_body=prime_block_of("X"),
        claude_body=claude_block_of("X"),
    )


def test_a_failing_migration_leaves_the_repo_at_its_release(tmp_path):
    chain = a.release_chain().with_failing_migration("R3").build(tmp_path / "releases")
    root = a.repo().with_release_installed(chain, "R1").build(tmp_path / "repo")

    got = observe(root, chain, "--areas", API_AND_WEB_AREAS)

    assert replace(got, notes=()) == upgrade(
        exit_code=1,
        starts_with_update=False,
        holds=(MIGRATION_FAILED,),
        notes=(),
        migrated=None,
        stamp_release="R1",
        script_context=context_of("R1"),
        prime_body=prime_block_of("R1"),
        claude_body=claude_block_of("R1"),
    )


def test_install_release_on_an_unstamped_repo_installs_that_release_and_stamps_it(
    tmp_path,
):
    chain = a.release_chain().with_migration("R2").build(tmp_path / "releases")
    root = a.repo().build(tmp_path / "repo")

    got = observe(root, chain, "--areas", API_AND_WEB_AREAS, "--release", "R2")

    assert replace(got, notes=()) == upgrade(
        starts_with_update=False,
        starts_with_install=True,
        holds=(),
        notes=(),
        migrated=None,
        stamp_release="R2",
        script_context=context_of("R2"),
        prime_body=prime_block_of("R2"),
        claude_body=claude_block_of("R2"),
        areas_file=json.loads(API_AND_WEB_AREAS),
    )
