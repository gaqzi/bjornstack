"""Black-box tests of script/install when a write after the scripts fails.

Black-box only, with no unit layer beneath it: the installer is a sh script
with no functions to call, so its one entry point is the command line. The
cases are few because each pins one failure point and what the next run does.

A failed upgrade must leave the repo at the one release the stamp names (the
scripts and both marked blocks), with PRIME.md and CLAUDE.md byte-identical
to before, so a rerun finishes the upgrade; a failed restore must be said and
the rerun must refuse naming the file. Every write is a temp file plus
`mv <temp> <target>`, so the failure is an mv shim keyed on its last argument
(the target) and the nth call to it. Scenario 3 guards against a return to
in-place writes: the cat shim would leave PRIME.md empty if it were written
with `cat x > PRIME.md`.
"""

import json
import os
import re
from dataclasses import dataclass, replace
from pathlib import Path

import pytest

from project_setup import a
from project_setup.a.release_chain import (
    OPEN_MARKER,
    claude_block_of,
    context_of,
    decisions_of,
    marked,
    prime_block_of,
)
from project_setup.a.repo import OWN_NOTES
from project_setup.installer import API_AND_WEB_AREAS, run_install_on_chain
from project_setup.readback import (
    lines_equal,
    managed_snapshot,
    migrated,
    refusal_keys,
    release_whose,
    release_whose_block,
    release_whose_files_the_stamp_holds,
    snapshot_drift,
    stamp_json,
    stamp_release,
)
from project_setup.shims import command_failing_on, mv_failing_on_calls

pytestmark = pytest.mark.slow

PRIME_TARGET = "*/.beads/PRIME.md"
CLAUDE_TARGET = "*/CLAUDE.md"
STAMP_TARGET = "*/.beads/workflow-project-setup.json"
AREAS_TARGET = "*/.beads/workflow-project-areas.json"


@dataclass(frozen=True)
class LateWrite:
    exits: tuple
    restore_lines: tuple
    stamp_release: str
    stamp_files_of: object
    stamp_migrated: object
    migrations_run: object
    script_context_of: object
    script_decisions_of: object
    prime_block_of: object
    claude_block_of: object
    prime_md: bytes
    claude_md: bytes
    kept_copies: tuple


def late_write(before, **overrides):
    """A run that went through from a repo that held `before` = (PRIME.md, CLAUDE.md) bytes: stamped at R2, every file R2's, PRIME.md and CLAUDE.md as the install rewrites them."""
    return replace(
        LateWrite(
            exits=(0,),
            restore_lines=(),
            stamp_release="R2",
            stamp_files_of="R2",
            stamp_migrated=None,
            migrations_run=None,
            script_context_of="R2",
            script_decisions_of="R2",
            prime_block_of="R2",
            claude_block_of="R2",
            prime_md=(OWN_NOTES + "\n" + marked(prime_block_of("R2"))).encode(),
            claude_md=before[1].replace(
                claude_block_of("R1").encode(), claude_block_of("R2").encode()
            ),
            kept_copies=(),
        ),
        **overrides,
    )


def restored_to_r1(before, **overrides):
    """A failed upgrade after which the repo is exactly as before: stamped at R1, every file R1's, PRIME.md and CLAUDE.md the same bytes."""
    return late_write(
        before,
        **{
            "exits": (1,),
            "stamp_release": "R1",
            "stamp_files_of": "R1",
            "script_context_of": "R1",
            "script_decisions_of": "R1",
            "prime_block_of": "R1",
            "claude_block_of": "R1",
            "prime_md": before[0],
            "claude_md": before[1],
            **overrides,
        },
    )


def observe(root, *runs):
    return LateWrite(
        exits=tuple(ran.exit_code for ran in runs),
        restore_lines=tuple(
            re.sub(r"(kept at ).*", r"\1<kept>", line)
            for ran in runs
            for line in ran.output.splitlines()
            if "restor" in line
        ),
        stamp_release=stamp_release(root),
        stamp_files_of=release_whose_files_the_stamp_holds(root),
        stamp_migrated=stamp_json(root).get("migrated"),
        migrations_run=migrated(root),
        script_context_of=release_whose(root, "script/context", context_of),
        script_decisions_of=release_whose(root, "script/decisions", decisions_of),
        prime_block_of=release_whose_block(root, ".beads/PRIME.md", prime_block_of),
        claude_block_of=release_whose_block(root, "CLAUDE.md", claude_block_of),
        prime_md=(root / ".beads" / "PRIME.md").read_bytes(),
        claude_md=(root / "CLAUDE.md").read_bytes(),
        kept_copies=tuple(
            (
                str(Path(kept).relative_to(root).parent / Path(kept).name[:-6]),
                Path(kept).read_bytes(),
            )
            for ran in runs
            for kept in re.findall(r"kept at (.+)$", ran.output, re.MULTILINE)
        ),
    )


def held_by(root):
    return (
        (root / ".beads" / "PRIME.md").read_bytes(),
        (root / "CLAUDE.md").read_bytes(),
    )


def upgrade_with_a_migration(tmp_path):
    """R1 <- R2 with R2's migration, R2 current; the repo at R1 with its own notes above PRIME.md's block."""
    chain = (
        a.release_chain()
        .with_current("R2")
        .with_migration("R2")
        .build(tmp_path / "releases")
    )
    root = (
        a.repo()
        .with_release_installed(chain, "R1")
        .with_own_notes_above_prime_block()
        .build(tmp_path / "repo")
    )
    return chain, root


def test_an_upgrade_that_runs_through_leaves_every_file_at_r2_and_keeps_the_own_notes(
    tmp_path,
):
    chain, root = upgrade_with_a_migration(tmp_path)
    before = held_by(root)

    ran = run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS)

    assert observe(root, ran) == late_write(before, migrations_run="R2\n")


@pytest.mark.parametrize(
    "target, nth",
    [
        (PRIME_TARGET, 1),
        (CLAUDE_TARGET, 1),
        (STAMP_TARGET, 2),
    ],
    ids=["PRIME.md", "CLAUDE.md", "stamp"],
)
def test_a_failed_final_write_of_a_file_restores_the_repo_to_the_stamps_release(
    tmp_path, target, nth
):
    chain, root = upgrade_with_a_migration(tmp_path)
    before = held_by(root)

    ran = run_install_on_chain(
        root,
        chain,
        "--areas",
        API_AND_WEB_AREAS,
        env=mv_failing_on_calls(tmp_path, (target, nth)),
    )

    assert observe(root, ran) == restored_to_r1(
        before,
        stamp_migrated="R2",
        migrations_run="R2\n",
        restore_lines=("install: the repo was restored to release R1",),
    )


@pytest.mark.parametrize(
    "target, nth",
    [
        (PRIME_TARGET, 1),
        (CLAUDE_TARGET, 1),
        (STAMP_TARGET, 2),
    ],
    ids=["PRIME.md", "CLAUDE.md", "stamp"],
)
def test_a_rerun_after_a_failed_final_write_completes_the_upgrade_without_migrating_again(
    tmp_path, target, nth
):
    chain, root = upgrade_with_a_migration(tmp_path)
    before = held_by(root)
    failed = run_install_on_chain(
        root,
        chain,
        "--areas",
        API_AND_WEB_AREAS,
        env=mv_failing_on_calls(tmp_path, (target, nth)),
    )

    rerun = run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS)

    assert observe(root, failed, rerun) == late_write(
        before,
        exits=(1, 0),
        migrations_run="R2\n",
        restore_lines=("install: the repo was restored to release R1",),
    )


@pytest.mark.parametrize(
    "target, nth",
    [
        (PRIME_TARGET, 1),
        (CLAUDE_TARGET, 1),
        (STAMP_TARGET, 2),
    ],
    ids=["PRIME.md", "CLAUDE.md", "stamp"],
)
def test_a_rerun_after_a_failed_final_write_says_it_updated_from_r1_to_r2(
    tmp_path, target, nth
):
    chain, root = upgrade_with_a_migration(tmp_path)
    run_install_on_chain(
        root,
        chain,
        "--areas",
        API_AND_WEB_AREAS,
        env=mv_failing_on_calls(tmp_path, (target, nth)),
    )

    rerun = run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS)

    assert [line for line in rerun.output.splitlines() if "updated" in line] == [
        "updated from release R1 to R2"
    ]


def two_migrations(tmp_path):
    """R1 <- R2 <- R3, R3 current, both R2 and R3 migrating; the repo at R1."""
    chain = (
        a.release_chain()
        .with_migration("R2")
        .with_migration("R3")
        .build(tmp_path / "releases")
    )
    root = a.repo().with_release_installed(chain, "R1").build(tmp_path / "repo")
    return chain, root


def test_a_failed_write_of_the_migrated_stamp_for_r3_leaves_the_stamp_naming_r2_as_migrated(
    tmp_path,
):
    chain, root = two_migrations(tmp_path)
    before = held_by(root)

    ran = run_install_on_chain(
        root,
        chain,
        "--areas",
        API_AND_WEB_AREAS,
        env=mv_failing_on_calls(tmp_path, (STAMP_TARGET, 2)),
    )

    assert observe(root, ran) == restored_to_r1(
        before, stamp_migrated="R2", migrations_run="R2\nR3\n"
    )


def test_a_rerun_after_a_failed_migrated_stamp_write_does_not_run_the_migration_of_r2_again(
    tmp_path,
):
    chain, root = two_migrations(tmp_path)
    before = held_by(root)
    failed = run_install_on_chain(
        root,
        chain,
        "--areas",
        API_AND_WEB_AREAS,
        env=mv_failing_on_calls(tmp_path, (STAMP_TARGET, 2)),
    )

    rerun = run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS)

    assert observe(root, failed, rerun) == late_write(
        before,
        exits=(1, 0),
        stamp_release="R3",
        stamp_files_of="R3",
        script_context_of="R3",
        script_decisions_of="R3",
        prime_block_of="R3",
        claude_block_of="R3",
        migrations_run="R2\nR3\nR3\n",
        prime_md=marked(prime_block_of("R3")).encode(),
        claude_md=before[1].replace(
            claude_block_of("R1").encode(), claude_block_of("R3").encode()
        ),
    )


@dataclass(frozen=True)
class AfterFailure:
    exit_code: int
    prime_md: bytes


def test_a_prime_md_write_that_fails_after_writing_nothing_leaves_prime_md_as_it_was(
    tmp_path,
):
    chain, root = upgrade_with_a_migration(tmp_path)
    before = held_by(root)
    nothing_written_then_fails = {
        "PATH": ":".join(
            [
                mv_failing_on_calls(tmp_path, (PRIME_TARGET, 1))["PATH"].split(":")[0],
                command_failing_on(
                    tmp_path,
                    "cat",
                    "*project-setup-prime-merged*",
                    "*/.PRIME.md.*",
                )["PATH"].split(":")[0],
                os.environ["PATH"],
            ]
        )
    }

    ran = run_install_on_chain(
        root, chain, "--areas", API_AND_WEB_AREAS, env=nothing_written_then_fails
    )

    assert AfterFailure(ran.exit_code, (root / ".beads" / "PRIME.md").read_bytes()) == (
        AfterFailure(1, before[0])
    )


def failed_restore_of_prime_md(tmp_path):
    """R2's migration runs, then the final stamp write fails (its 2nd call, after the migrated write) and so does the 2nd mv onto PRIME.md, which is the restore's."""
    chain = (
        a.release_chain()
        .with_current("R2")
        .with_migration("R2")
        .build(tmp_path / "releases")
    )
    root = a.repo().with_release_installed(chain, "R1").build(tmp_path / "repo")
    before = held_by(root)
    failed = run_install_on_chain(
        root,
        chain,
        "--areas",
        API_AND_WEB_AREAS,
        env=mv_failing_on_calls(tmp_path, (STAMP_TARGET, 2), (PRIME_TARGET, 2)),
    )
    return chain, root, before, failed


def test_a_restore_that_fails_too_says_which_file_it_could_not_put_back(tmp_path):
    _chain, root, before, failed = failed_restore_of_prime_md(tmp_path)

    assert observe(root, failed) == restored_to_r1(
        before,
        prime_block_of="R2",
        prime_md=marked(prime_block_of("R2")).encode(),
        stamp_migrated="R2",
        migrations_run="R2\n",
        restore_lines=(
            f"install: could not restore {root}/.beads/PRIME.md; the stamp no longer matches it; the pre-run copy is kept at <kept>",
        ),
        kept_copies=((".beads/.PRIME.md.", before[0]),),
    )


def test_a_rerun_after_a_failed_restore_refuses_naming_the_file_that_differs(tmp_path):
    chain, root, _before, _failed = failed_restore_of_prime_md(tmp_path)

    rerun = run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS)

    assert (
        rerun.exit_code,
        refusal_keys(rerun.output, "refusing: these differ from release R1:"),
    ) == (
        1,
        (".beads/PRIME.md#block",),
    )


def test_a_rerun_after_a_failed_restore_changes_no_managed_file(tmp_path):
    chain, root, _before, _failed = failed_restore_of_prime_md(tmp_path)
    snapshot = managed_snapshot(root)

    run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS)

    assert snapshot_drift(snapshot, managed_snapshot(root)) == ((), ())


@dataclass(frozen=True)
class FreshLateFailure:
    exit_code: int
    stamp_exists: bool
    prime_first_line: str


def fresh_with_own_prime_md(tmp_path):
    chain = a.release_chain().with_current("R2").build(tmp_path / "releases")
    root = (
        a.repo().with_file_text(".beads/PRIME.md", OWN_NOTES).build(tmp_path / "repo")
    )
    return chain, root


@pytest.mark.parametrize(
    "target",
    [AREAS_TARGET, STAMP_TARGET],
    ids=["areas file", "stamp"],
)
def test_a_failed_write_of_the_areas_file_or_stamp_in_a_fresh_install_leaves_no_stamp_and_the_own_notes(
    tmp_path, target
):
    chain, root = fresh_with_own_prime_md(tmp_path)

    ran = run_install_on_chain(
        root,
        chain,
        "--areas",
        API_AND_WEB_AREAS,
        env=mv_failing_on_calls(tmp_path, (target, 1)),
    )

    assert FreshLateFailure(
        ran.exit_code,
        (root / ".beads" / "workflow-project-setup.json").exists(),
        (root / ".beads" / "PRIME.md").read_text().splitlines()[0],
    ) == FreshLateFailure(1, False, "# Our own notes")


@dataclass(frozen=True)
class FreshRerun:
    exit_code: int
    installed_line: str
    stamp_release: str
    areas: object
    prime_first_line: str
    prime_marker_lines: int
    prime_block_of: object


@pytest.mark.parametrize(
    "target",
    [AREAS_TARGET, STAMP_TARGET],
    ids=["areas file", "stamp"],
)
def test_a_rerun_after_a_failed_write_in_a_fresh_install_completes_it_with_one_block(
    tmp_path, target
):
    chain, root = fresh_with_own_prime_md(tmp_path)
    run_install_on_chain(
        root,
        chain,
        "--areas",
        API_AND_WEB_AREAS,
        env=mv_failing_on_calls(tmp_path, (target, 1)),
    )

    rerun = run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS)

    prime = (root / ".beads" / "PRIME.md").read_text()
    assert FreshRerun(
        rerun.exit_code,
        rerun.output.splitlines()[0],
        stamp_release(root),
        json.loads((root / ".beads" / "workflow-project-areas.json").read_text()),
        prime.splitlines()[0],
        lines_equal(prime, OPEN_MARKER),
        release_whose_block(root, ".beads/PRIME.md", prime_block_of),
    ) == FreshRerun(
        0,
        "installed release R2",
        "R2",
        json.loads(API_AND_WEB_AREAS),
        "# Our own notes",
        1,
        "R2",
    )
