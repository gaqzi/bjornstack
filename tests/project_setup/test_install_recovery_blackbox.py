"""Black-box tests of script/install recovering after a run that did not finish.

Black-box only, with no unit layer beneath it: the installer is a sh script
with no functions to call, so its one entry point is the command line.
Each case builds a release chain (R1 <- R2 <- R3) and a repo in the test's
tmp dir, runs the installer one or more times against the chain, and reads
back what the runs left as one Recovery.

The default state is one run that went through and left the repo stamped at
R2 with no migration run; each test overrides what differs. The migration
cases read `.beads/migrated`, which each shipped migration appends its
release name to. The stamp says what an unfinished upgrade left: "release"
and "files" are those of the last full install, and "migrated" names the
last release whose migration completed since. The invariant of the default
is pinned by the fresh-install tests, so this file has no invariant test of
its own.

The installer makes five temp files when it upgrades. The failing-mktemp
cases put a shim first on PATH that fails the Nth call, for each N, to prove
every one is made before the first migration runs.
"""

import json
import os
import shutil
from dataclasses import dataclass, replace

import pytest

from project_setup import a
from project_setup.a.release_chain import NAMES, context_of, files_of, note_of
from project_setup.installer import API_AND_WEB_AREAS, run_install_on_chain
from project_setup.readback import migrated, stamp_release

pytestmark = pytest.mark.slow

AREAS_PATH = ".beads/workflow-project-areas.json"
NOTES = {note_of(name) for name in NAMES}


@dataclass(frozen=True)
class Recovery:
    exits: tuple
    update_line: object
    script_context_of: object
    failure_line: object
    refusal_line: object
    notes: tuple
    migrated: object
    stamp_release: str
    stamp_migrated: object
    stamp_files_of: object


def recovery(**overrides):
    """One run that went through: stamped at R2 with R2's files, no migration ran, no note printed."""
    return replace(
        Recovery(
            exits=(0,),
            update_line=None,
            script_context_of="R2",
            failure_line=None,
            refusal_line=None,
            notes=(),
            migrated=None,
            stamp_release="R2",
            stamp_migrated=None,
            stamp_files_of="R2",
        ),
        **overrides,
    )


def stamp_of(root):
    return json.loads((root / ".beads" / "workflow-project-setup.json").read_text())


def release_whose_files_the_stamp_holds(root):
    held = stamp_of(root)["files"]
    return next((name for name in NAMES if files_of(name) == held), None)


def release_whose_script_context_the_repo_holds(root):
    held = (root / "script" / "context").read_text()
    return next((name for name in NAMES if context_of(name) == held), None)


def line_holding(output, needle):
    return next((line for line in output.splitlines() if needle in line), None)


def observe(root, *runs):
    last = runs[-1].output
    return Recovery(
        exits=tuple(ran.exit_code for ran in runs),
        update_line=last.splitlines()[0]
        if last.startswith("updated from release ")
        else None,
        script_context_of=release_whose_script_context_the_repo_holds(root),
        failure_line=line_holding(last, " failed, still at release "),
        refusal_line=line_holding(last, " is not on the chain to "),
        notes=tuple(line for line in last.splitlines() if line in NOTES),
        migrated=migrated(root),
        stamp_release=stamp_release(root),
        stamp_migrated=stamp_of(root).get("migrated"),
        stamp_files_of=release_whose_files_the_stamp_holds(root),
    )


def stamped_with_migrated(root, name):
    """The stamp as an unfinished upgrade left it: the installed release's, plus migrated."""
    path = root / ".beads" / "workflow-project-setup.json"
    path.write_text(json.dumps({**stamp_of(root), "migrated": name}))


def test_a_refused_fresh_install_that_is_retried_is_upgraded_when_a_later_release_becomes_current(
    tmp_path,
):
    chain = a.release_chain().with_current("R2").build(tmp_path / "releases")
    root = (
        a.repo()
        # the areas the install is given, so that only the mode refuses it
        .with_read_only_file(AREAS_PATH, API_AND_WEB_AREAS)
        .build(tmp_path / "repo")
    )
    refused = run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS)
    (root / AREAS_PATH).chmod(0o644)
    retried = run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS)
    (chain / "current").write_text("R3\n")

    upgraded = run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS)

    assert observe(root, refused, retried, upgraded) == recovery(
        exits=(1, 0, 0),
        update_line="updated from release R2 to R3",
        notes=("note R3",),
        stamp_release="R3",
        stamp_files_of="R3",
        script_context_of="R3",
    )


def test_a_migration_that_fails_midway_leaves_the_files_at_the_old_release_and_migrated_at_the_last_that_ran(
    tmp_path,
):
    chain = (
        a.release_chain()
        .with_migration("R2")
        .with_failing_migration("R3")
        .build(tmp_path / "releases")
    )
    root = a.repo().with_release_installed(chain, "R1").build(tmp_path / "repo")

    ran = run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS)

    assert observe(root, ran) == recovery(
        exits=(1,),
        failure_line="migration R3 failed, still at release R1, migrations done: R2",
        migrated="R2\n",
        stamp_release="R1",
        stamp_migrated="R2",
        stamp_files_of="R1",
        script_context_of="R1",
    )


def test_a_first_migration_that_fails_says_where_it_stopped_without_naming_a_migration_done(
    tmp_path,
):
    chain = (
        a.release_chain()
        .with_failing_migration("R2")
        .with_migration("R3")
        .build(tmp_path / "releases")
    )
    root = a.repo().with_release_installed(chain, "R1").build(tmp_path / "repo")

    ran = run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS)

    assert observe(root, ran) == recovery(
        exits=(1,),
        failure_line="migration R2 failed, still at release R1",
        stamp_release="R1",
        stamp_files_of="R1",
        script_context_of="R1",
    )


def test_a_retry_after_the_failing_migration_is_fixed_runs_each_migration_once_and_prints_every_note(
    tmp_path,
):
    broken = (
        a.release_chain()
        .with_migration("R2")
        .with_failing_migration("R3")
        .build(tmp_path / "broken")
    )
    fixed = (
        a.release_chain()
        .with_migration("R2")
        .with_migration("R3")
        .build(tmp_path / "fixed")
    )
    root = a.repo().with_release_installed(broken, "R1").build(tmp_path / "repo")
    failed = run_install_on_chain(root, broken, "--areas", API_AND_WEB_AREAS)

    retried = run_install_on_chain(root, fixed, "--areas", API_AND_WEB_AREAS)

    assert observe(root, failed, retried) == recovery(
        exits=(1, 0),
        update_line="updated from release R1 to R3",
        notes=("note R2", "note R3"),
        migrated="R2\nR3\n",
        stamp_release="R3",
        stamp_files_of="R3",
        script_context_of="R3",
    )


def test_a_failed_run_is_finished_by_installing_the_release_whose_migration_already_ran(
    tmp_path,
):
    chain = (
        a.release_chain()
        .with_migration("R2")
        .with_failing_migration("R3")
        .build(tmp_path / "releases")
    )
    root = a.repo().with_release_installed(chain, "R1").build(tmp_path / "repo")
    failed = run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS)

    finished = run_install_on_chain(
        root, chain, "--areas", API_AND_WEB_AREAS, "--release", "R2"
    )

    assert observe(root, failed, finished) == recovery(
        exits=(1, 0),
        update_line="updated from release R1 to R2",
        notes=("note R2",),
        migrated="R2\n",
    )


def test_a_migrated_release_that_is_after_the_target_is_refused_as_off_the_chain(
    tmp_path,
):
    chain = (
        a.release_chain()
        .with_migration("R2")
        .with_migration("R3")
        .build(tmp_path / "releases")
    )
    root = a.repo().with_release_installed(chain, "R1").build(tmp_path / "repo")
    stamped_with_migrated(root, "R3")

    ran = run_install_on_chain(
        root, chain, "--areas", API_AND_WEB_AREAS, "--release", "R2"
    )

    assert observe(root, ran) == recovery(
        exits=(1,),
        refusal_line="install: release R3 is not on the chain to R2, refusing",
        stamp_release="R1",
        stamp_migrated="R3",
        stamp_files_of="R1",
        script_context_of="R1",
    )


def test_a_stamp_with_migrated_is_not_already_at_its_release_so_the_same_release_is_refused_as_off_the_chain(
    tmp_path,
):
    chain = a.release_chain().with_migration("R2").build(tmp_path / "releases")
    root = a.repo().with_release_installed(chain, "R1").build(tmp_path / "repo")
    stamped_with_migrated(root, "R2")

    ran = run_install_on_chain(
        root, chain, "--areas", API_AND_WEB_AREAS, "--release", "R1"
    )

    assert observe(root, ran) == recovery(
        exits=(1,),
        refusal_line="install: release R2 is not on the chain to R1, refusing",
        stamp_release="R1",
        stamp_migrated="R2",
        stamp_files_of="R1",
        script_context_of="R1",
    )


OFF_CHAIN = [
    pytest.param(
        "R1",
        "install: release R1 is not on the chain to R3, refusing",
        id="the stamped release itself",
    ),
    pytest.param(
        "X9",
        "install: release X9 is not on the chain to R3, refusing",
        id="a release no chain names",
    ),
    pytest.param(
        "R2 R3",
        "install: an unrecognised release is not on the chain to R3, refusing",
        id="two releases' names run together",
    ),
]


@pytest.mark.parametrize("name, refusal", OFF_CHAIN)
def test_a_migrated_that_is_not_exactly_one_release_between_the_stamped_and_the_target_is_refused(
    tmp_path,
    name,
    refusal,
):
    chain = (
        a.release_chain()
        .with_migration("R2")
        .with_migration("R3")
        .build(tmp_path / "releases")
    )
    root = a.repo().with_release_installed(chain, "R1").build(tmp_path / "repo")
    stamped_with_migrated(root, name)

    ran = run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS)

    assert observe(root, ran) == recovery(
        exits=(1,),
        refusal_line=refusal,
        stamp_release="R1",
        stamp_migrated=name,
        stamp_files_of="R1",
        script_context_of="R1",
    )


def test_a_second_failure_after_a_partial_run_still_lists_the_migration_the_first_run_did(
    tmp_path,
):
    chain = (
        a.release_chain()
        .with_migration("R2")
        .with_failing_migration("R3")
        .build(tmp_path / "releases")
    )
    root = a.repo().with_release_installed(chain, "R1").build(tmp_path / "repo")
    first = run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS)

    second = run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS)

    assert observe(root, first, second) == recovery(
        exits=(1, 1),
        failure_line="migration R3 failed, still at release R1, migrations done: R2",
        migrated="R2\n",
        stamp_release="R1",
        stamp_migrated="R2",
        stamp_files_of="R1",
        script_context_of="R1",
    )


def test_a_migration_that_cannot_get_a_temp_file_fails_the_install_before_any_migration_runs(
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
        env={"TMPDIR": str(tmp_path / "missing")},
    )

    assert observe(root, ran) == recovery(
        exits=(1,),
        stamp_release="R1",
        stamp_files_of="R1",
        script_context_of="R1",
    )


def mktemp_failing_on_call(tmp_path, n):
    """An env whose PATH starts with a mktemp that fails its nth call and runs the real one otherwise."""
    shim = tmp_path / "shim"
    shim.mkdir()
    (shim / "mktemp").write_text(
        "#!/bin/sh\n"
        f"count=$(cat '{tmp_path}/mktemp-calls' 2>/dev/null || echo 0)\n"
        f"echo $((count + 1)) > '{tmp_path}/mktemp-calls'\n"
        f"[ $((count + 1)) = {n} ] && exit 1\n"
        f"exec '{shutil.which('mktemp')}' \"$@\"\n"
    )
    (shim / "mktemp").chmod(0o755)
    return {"PATH": f"{shim}:{os.environ['PATH']}"}


@pytest.mark.parametrize("n", [1, 2, 3, 4, 5], ids=lambda n: f"the {n}th temp file")
def test_an_upgrade_that_fails_to_make_any_one_of_its_temp_files_runs_no_migration(
    tmp_path, n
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
        env=mktemp_failing_on_call(tmp_path, n),
    )

    assert observe(root, ran) == recovery(
        exits=(1,),
        stamp_release="R1",
        stamp_files_of="R1",
        script_context_of="R1",
    )
