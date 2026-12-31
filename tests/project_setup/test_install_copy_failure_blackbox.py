"""Black-box tests of script/install when copying a shipped file fails.

Black-box only, with no unit layer beneath it: the installer is a sh script
with no functions to call, so its one entry point is the command line.
Each case builds a release chain (R1 <- R2 <- R3, R2 current) and a repo
stamped at R1, runs the installer, and reads back what it left as one
CopyOutcome: the exit code, the release the stamp names, the release whose
files the stamp holds, and the release each shipped script matches.

A stamp must tell the truth: every stamped file's content (both scripts and
both marked blocks) matches the stamp's release. A failed copy also leaves
no migration run, and a read-only script/ with writable files in it does not
stop an upgrade. The modes of the two scripts are pinned for upgrade and
fresh install alike. The failing-cp case puts a shim first on PATH that fails
the 2nd cp call (script/decisions, after script/context was copied) and
runs the real cp otherwise.
"""

import os
import shutil
from dataclasses import dataclass, replace

import pytest

from project_setup import a
from project_setup.a.release_chain import (
    claude_block_of,
    context_of,
    decisions_of,
    prime_block_of,
)
from project_setup.installer import API_AND_WEB_AREAS, run_install_on_chain
from project_setup.readback import (
    migrated,
    mode_of,
    release_whose,
    release_whose_block,
    release_whose_files_the_stamp_holds,
    stamp_json,
    stamp_release,
)
from project_setup.shims import command_failing_on, commands_failing_on

pytestmark = pytest.mark.slow


@dataclass(frozen=True)
class CopyOutcome:
    exits: tuple
    stamp_release: str
    stamp_files_of: object
    script_context_of: object
    script_decisions_of: object
    prime_block_of: object
    claude_block_of: object
    migrated: object
    stamp_has_migrated: bool
    restore_lines: tuple


def copy_outcome(**overrides):
    """One run that went through: stamped at R2, every shipped file R2's."""
    return replace(
        CopyOutcome(
            exits=(0,),
            stamp_release="R2",
            stamp_files_of="R2",
            script_context_of="R2",
            script_decisions_of="R2",
            prime_block_of="R2",
            claude_block_of="R2",
            migrated=None,
            stamp_has_migrated=False,
            restore_lines=(),
        ),
        **overrides,
    )


def observe(root, *runs):
    return CopyOutcome(
        exits=tuple(ran.exit_code for ran in runs),
        stamp_release=stamp_release(root),
        stamp_files_of=release_whose_files_the_stamp_holds(root),
        script_context_of=release_whose(root, "script/context", context_of),
        script_decisions_of=release_whose(root, "script/decisions", decisions_of),
        prime_block_of=release_whose_block(root, ".beads/PRIME.md", prime_block_of),
        claude_block_of=release_whose_block(root, "CLAUDE.md", claude_block_of),
        migrated=migrated(root),
        stamp_has_migrated="migrated" in stamp_json(root),
        restore_lines=tuple(
            line for ran in runs for line in ran.output.splitlines() if "restor" in line
        ),
    )


def cp_failing_on_call(tmp_path, n):
    """An env whose PATH starts with a cp that fails its nth call and runs the real one otherwise."""
    shim = tmp_path / "shim"
    shim.mkdir()
    (shim / "cp").write_text(
        "#!/bin/sh\n"
        f"count=$(cat '{tmp_path}/cp-calls' 2>/dev/null || echo 0)\n"
        f"echo $((count + 1)) > '{tmp_path}/cp-calls'\n"
        f"[ $((count + 1)) = {n} ] && exit 1\n"
        f"exec '{shutil.which('cp')}' \"$@\"\n"
    )
    (shim / "cp").chmod(0o755)
    return {"PATH": f"{shim}:{os.environ['PATH']}"}


def stamped_at_r1_with_r2_current(tmp_path):
    chain = a.release_chain().with_current("R2").build(tmp_path / "releases")
    root = a.repo().with_release_installed(chain, "R1").build(tmp_path / "repo")
    return chain, root


def test_a_copy_that_fails_after_the_first_shipped_file_leaves_every_stamped_file_at_the_stamps_release(
    tmp_path,
):
    chain, root = stamped_at_r1_with_r2_current(tmp_path)

    ran = run_install_on_chain(
        root,
        chain,
        "--areas",
        API_AND_WEB_AREAS,
        env=cp_failing_on_call(tmp_path, 2),
    )

    assert observe(root, ran) == copy_outcome(
        exits=(1,),
        stamp_release="R1",
        stamp_files_of="R1",
        script_context_of="R1",
        script_decisions_of="R1",
        prime_block_of="R1",
        claude_block_of="R1",
    )


def test_a_rerun_with_the_cause_removed_completes_the_upgrade(tmp_path):
    chain, root = stamped_at_r1_with_r2_current(tmp_path)
    failed = run_install_on_chain(
        root,
        chain,
        "--areas",
        API_AND_WEB_AREAS,
        env=cp_failing_on_call(tmp_path, 2),
    )

    rerun = run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS)

    assert observe(root, failed, rerun) == copy_outcome(exits=(1, 0))


def test_a_failed_copy_in_an_upgrade_with_a_migration_runs_no_migration_and_changes_nothing(
    tmp_path,
):
    chain = (
        a.release_chain()
        .with_current("R2")
        .with_migration("R2")
        .build(tmp_path / "releases")
    )
    root = a.repo().with_release_installed(chain, "R1").build(tmp_path / "repo")

    ran = run_install_on_chain(
        root,
        chain,
        "--areas",
        API_AND_WEB_AREAS,
        env=cp_failing_on_call(tmp_path, 2),
    )

    assert observe(root, ran) == copy_outcome(
        exits=(1,),
        stamp_release="R1",
        stamp_files_of="R1",
        script_context_of="R1",
        script_decisions_of="R1",
        prime_block_of="R1",
        claude_block_of="R1",
    )


def cat_failing_on_staged_decisions(tmp_path):
    """An env whose PATH starts with a cat that fails when handed the staged decisions file and runs the real one otherwise."""
    shim = tmp_path / "cat-shim"
    shim.mkdir()
    (shim / "cat").write_text(
        "#!/bin/sh\n"
        'case "$1" in *project-setup-decisions.*) exit 1;; esac\n'
        f"exec '{shutil.which('cat')}' \"$@\"\n"
    )
    (shim / "cat").chmod(0o755)
    return {"PATH": f"{shim}:{os.environ['PATH']}"}


def test_a_failed_write_of_script_decisions_leaves_every_stamped_file_at_the_stamps_release(
    tmp_path,
):
    chain, root = stamped_at_r1_with_r2_current(tmp_path)

    ran = run_install_on_chain(
        root,
        chain,
        "--areas",
        API_AND_WEB_AREAS,
        env=cat_failing_on_staged_decisions(tmp_path),
    )

    assert observe(root, ran) == copy_outcome(
        exits=(1,),
        stamp_release="R1",
        stamp_files_of="R1",
        script_context_of="R1",
        script_decisions_of="R1",
        prime_block_of="R1",
        claude_block_of="R1",
        restore_lines=(
            f"install: could not write {root}/script/decisions; the repo was restored to release R1",
        ),
    )


def cat_failing_on_staged_decisions_and_its_backup(tmp_path):
    """An env whose PATH starts with a cat that fails when handed the staged decisions file or its backup and runs the real one otherwise."""
    shim = tmp_path / "cat-shim"
    shim.mkdir()
    (shim / "cat").write_text(
        "#!/bin/sh\n"
        'case "$1" in *project-setup-decisions.*|*project-setup-backup-decisions.*) exit 1;; esac\n'
        f"exec '{shutil.which('cat')}' \"$@\"\n"
    )
    (shim / "cat").chmod(0o755)
    return {"PATH": f"{shim}:{os.environ['PATH']}"}


def test_a_failed_write_of_script_decisions_whose_restore_also_fails_says_it_was_not_restored_and_restores_script_context(
    tmp_path,
):
    chain, root = stamped_at_r1_with_r2_current(tmp_path)

    ran = run_install_on_chain(
        root,
        chain,
        "--areas",
        API_AND_WEB_AREAS,
        env=cat_failing_on_staged_decisions_and_its_backup(tmp_path),
    )

    assert observe(root, ran) == copy_outcome(
        exits=(1,),
        stamp_release="R1",
        stamp_files_of="R1",
        script_context_of="R1",
        script_decisions_of=None,
        prime_block_of="R1",
        claude_block_of="R1",
        restore_lines=(
            f"install: could not restore {root}/script/decisions; the stamp no longer matches it",
        ),
    )


def test_a_rerun_after_a_failed_write_of_script_decisions_completes_the_upgrade(
    tmp_path,
):
    chain, root = stamped_at_r1_with_r2_current(tmp_path)
    failed = run_install_on_chain(
        root,
        chain,
        "--areas",
        API_AND_WEB_AREAS,
        env=cat_failing_on_staged_decisions(tmp_path),
    )

    rerun = run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS)

    assert observe(root, failed, rerun) == copy_outcome(
        exits=(1, 0),
        restore_lines=(
            f"install: could not write {root}/script/decisions; the repo was restored to release R1",
        ),
    )


def cat_failing_on(tmp_path, *globs):
    return command_failing_on(tmp_path, "cat", *globs)


STAGED_CONTEXT = "*project-setup-context.*"
STAGED_DECISIONS = "*project-setup-decisions.*"
# awk builds the merged PRIME.md from the prime block; failing it fails before
# PRIME.md is opened, so the file is not truncated and only the order of writes
# is under test.
PRIME_BLOCK_ARGUMENT = "block=*project-setup-prime.*"


def test_a_failed_write_of_script_context_names_it_and_leaves_every_stamped_file_at_the_stamps_release(
    tmp_path,
):
    chain, root = stamped_at_r1_with_r2_current(tmp_path)

    ran = run_install_on_chain(
        root,
        chain,
        "--areas",
        API_AND_WEB_AREAS,
        env=cat_failing_on(tmp_path, STAGED_CONTEXT),
    )

    assert observe(root, ran) == copy_outcome(
        exits=(1,),
        stamp_release="R1",
        stamp_files_of="R1",
        script_context_of="R1",
        script_decisions_of="R1",
        prime_block_of="R1",
        claude_block_of="R1",
        restore_lines=(
            f"install: could not write {root}/script/context; the repo was restored to release R1",
        ),
    )


@dataclass(frozen=True)
class FreshFailure:
    exits: tuple
    write_lines: tuple


def fresh_failure(**overrides):
    return replace(FreshFailure(exits=(1,), write_lines=()), **overrides)


@pytest.mark.parametrize(
    "failing_glob, failed",
    [
        (STAGED_CONTEXT, "script/context"),
        (STAGED_DECISIONS, "script/decisions"),
    ],
)
def test_a_failed_write_of_a_script_in_a_fresh_install_names_the_one_that_failed(
    tmp_path, failing_glob, failed
):
    chain = a.release_chain().with_current("R2").build(tmp_path / "releases")
    root = a.repo().build(tmp_path / "repo")

    ran = run_install_on_chain(
        root,
        chain,
        "--areas",
        API_AND_WEB_AREAS,
        env=cat_failing_on(tmp_path, failing_glob),
    )

    assert FreshFailure(
        exits=(ran.exit_code,),
        write_lines=tuple(
            line for line in ran.output.splitlines() if "could not" in line
        ),
    ) == fresh_failure(write_lines=(f"install: could not write {root}/{failed}",))


def test_a_failed_write_of_prime_md_after_the_scripts_were_written_leaves_every_stamped_file_at_the_stamps_release(
    tmp_path,
):
    chain, root = stamped_at_r1_with_r2_current(tmp_path)

    ran = run_install_on_chain(
        root,
        chain,
        "--areas",
        API_AND_WEB_AREAS,
        env=command_failing_on(tmp_path, "awk", PRIME_BLOCK_ARGUMENT),
    )

    assert observe(root, ran) == copy_outcome(
        exits=(1,),
        stamp_release="R1",
        stamp_files_of="R1",
        script_context_of="R1",
        script_decisions_of="R1",
        prime_block_of="R1",
        claude_block_of="R1",
        restore_lines=("install: the repo was restored to release R1",),
    )


def test_a_failed_write_of_prime_md_whose_restore_of_script_decisions_also_fails_says_it_was_not_restored(
    tmp_path,
):
    chain, root = stamped_at_r1_with_r2_current(tmp_path)

    ran = run_install_on_chain(
        root,
        chain,
        "--areas",
        API_AND_WEB_AREAS,
        env=commands_failing_on(
            tmp_path,
            ("awk", (PRIME_BLOCK_ARGUMENT,)),
            ("cat", ("*project-setup-backup-decisions.*",)),
        ),
    )

    assert observe(root, ran) == copy_outcome(
        exits=(1,),
        stamp_release="R1",
        stamp_files_of="R1",
        script_context_of="R1",
        script_decisions_of=None,
        prime_block_of="R1",
        claude_block_of="R1",
        restore_lines=(
            f"install: could not restore {root}/script/decisions; the stamp no longer matches it",
        ),
    )


def test_a_rerun_after_a_failed_write_of_prime_md_completes_the_upgrade(tmp_path):
    chain, root = stamped_at_r1_with_r2_current(tmp_path)
    failed = run_install_on_chain(
        root,
        chain,
        "--areas",
        API_AND_WEB_AREAS,
        env=command_failing_on(tmp_path, "awk", PRIME_BLOCK_ARGUMENT),
    )

    rerun = run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS)

    assert observe(root, failed, rerun) == copy_outcome(
        exits=(1, 0),
        restore_lines=("install: the repo was restored to release R1",),
    )


@dataclass(frozen=True)
class ScriptModes:
    context: str
    decisions: str


def script_modes(**overrides):
    return replace(
        ScriptModes(context="-rwxr-xr-x", decisions="-rwxr-xr-x"), **overrides
    )


@pytest.fixture
def umask_022():
    before = os.umask(0o022)
    yield
    os.umask(before)


def modes_of(root):
    return ScriptModes(
        context=mode_of(root / "script" / "context"),
        decisions=mode_of(root / "script" / "decisions"),
    )


def test_an_upgrade_leaves_both_scripts_executable_as_a_fresh_install_does(
    tmp_path, umask_022
):
    chain = a.release_chain().with_current("R2").build(tmp_path / "releases")
    root = a.repo().with_release_installed(chain, "R1").build(tmp_path / "repo")

    run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS)

    assert modes_of(root) == script_modes()


def test_a_fresh_install_leaves_both_scripts_executable(tmp_path, umask_022):
    chain = a.release_chain().with_current("R2").build(tmp_path / "releases")
    root = a.repo().build(tmp_path / "repo")

    run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS)

    assert modes_of(root) == script_modes()


@pytest.fixture
def writable_script_dir(tmp_path):
    yield
    script = tmp_path / "repo" / "script"
    if script.is_dir():
        os.chmod(script, 0o755)


def test_an_upgrade_completes_when_script_is_read_only_but_the_files_in_it_are_writable(
    tmp_path, writable_script_dir
):
    chain = (
        a.release_chain()
        .with_current("R2")
        .with_migration("R2")
        .build(tmp_path / "releases")
    )
    root = (
        a.repo()
        .with_release_installed(chain, "R1")
        .with_read_only_directory("script")
        .build(tmp_path / "repo")
    )

    ran = run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS)

    assert observe(root, ran) == copy_outcome(migrated="R2\n")
