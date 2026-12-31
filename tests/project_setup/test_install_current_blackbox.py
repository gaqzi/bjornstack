"""Black-box tests of script/install on a repo already at the current release.

Black-box only, with no unit layer beneath it: the installer is a sh script
with no functions to call, so its one entry point is the command line. Each
case builds a repo installed at the current release and committed, runs the
installer a second time as a subprocess with the arguments the test shows,
and reads the repo back.

The seven tests are individual, with no table. Two pin what the install
does at the surface when the stamp is not current (refused as off the
chain, or a fresh install that stamps the current release); the walk
itself is test_install_upgrade_blackbox.py. The expected release name is
read from releases/current, the independent oracle the installer's own
output is compared against. Rows where the first line is not under test
compare with it blanked, so the message wording stays free.
"""

import os
from dataclasses import dataclass, replace

import pytest

from project_setup import a
from project_setup.installer import API_AND_WEB_AREAS, run_install
from project_setup.readback import (
    area_keys,
    git_status,
    managed_snapshot,
    snapshot_drift,
    stamp_release,
    temp_files,
)
from project_setup.scripts import release_dir

pytestmark = pytest.mark.slow

RELEASE = release_dir().name
ALREADY_CURRENT = f"already at release {RELEASE[:12]}"
OTHER_RELEASE = RELEASE[:12] + "-other-release"
OFF_CHAIN = "is not on the chain"
INSTALLED = "installed release"


@dataclass(frozen=True)
class SecondInstall:
    exit_code: int
    first_output_line: str
    git_status: str
    area_keys: tuple
    temp_files: int
    rewritten: tuple
    new_tmp_entries: tuple


def second_install(**overrides):
    return replace(
        SecondInstall(
            exit_code=0,
            first_output_line=ALREADY_CURRENT,
            git_status="",
            area_keys=("api", "web"),
            temp_files=0,
            rewritten=(),
            new_tmp_entries=(),
        ),
        **overrides,
    )


def observe(root, *args):
    before = managed_snapshot(root)

    ran = run_install(root, *args)

    rewritten, new_tmp_entries = snapshot_drift(before, managed_snapshot(root))
    return SecondInstall(
        exit_code=ran.exit_code,
        first_output_line=(ran.output.splitlines() or [""])[0],
        git_status=git_status(root),
        area_keys=area_keys(root),
        temp_files=temp_files(root),
        rewritten=rewritten,
        new_tmp_entries=new_tmp_entries,
    )


def blank_first_line(state):
    return replace(state, first_output_line="")


def test_a_second_install_changes_nothing_and_names_the_release(tmp_path):
    root = a.repo().with_committed_install().build(tmp_path / "repo")

    got = observe(root, "--areas", API_AND_WEB_AREAS)

    assert got == second_install()


def test_a_second_install_with_a_new_area_ignores_it(tmp_path):
    root = a.repo().with_committed_install().build(tmp_path / "repo")
    ops = a.areas().with_area("ops", dirs=["src/ops/"]).text()

    got = observe(root, "--areas", ops)

    assert got == second_install()


@dataclass(frozen=True)
class NotCurrent:
    exit_code: int
    holds: tuple
    starts_with_install: bool
    stamp_release: str


def not_current(**overrides):
    """A stamp that differs after character 12: refused as off the chain, the stamp kept."""
    return replace(
        NotCurrent(
            exit_code=1,
            holds=(OFF_CHAIN,),
            starts_with_install=False,
            stamp_release=OTHER_RELEASE,
        ),
        **overrides,
    )


def observe_not_current(root):
    ran = run_install(root, "--areas", API_AND_WEB_AREAS)

    return NotCurrent(
        exit_code=ran.exit_code,
        holds=tuple(phrase for phrase in (OFF_CHAIN,) if phrase in ran.output),
        starts_with_install=ran.output.startswith(INSTALLED),
        stamp_release=stamp_release(root),
    )


def test_a_stamp_differing_after_character_12_is_refused_as_off_the_chain(tmp_path):
    root = (
        a.repo()
        .with_committed_install()
        .with_stamped_release(OTHER_RELEASE)
        .build(tmp_path / "repo")
    )

    got = observe_not_current(root)

    assert got == not_current()


def test_a_missing_stamp_installs_the_current_release_and_writes_the_stamp(tmp_path):
    root = (
        a.repo()
        .with_committed_install()
        .without_file(".beads/workflow-project-setup.json")
        .build(tmp_path / "repo")
    )

    got = observe_not_current(root)

    assert got == not_current(
        exit_code=0, holds=(), starts_with_install=True, stamp_release=RELEASE
    )


def test_a_malformed_areas_argument_is_refused_and_writes_nothing(tmp_path):
    root = a.repo().with_committed_install().build(tmp_path / "repo")

    got = observe(root, "--areas", "not json")

    assert blank_first_line(got) == blank_first_line(second_install(exit_code=2))


def test_a_managed_path_symlinked_outside_is_refused_and_the_outside_file_kept(
    tmp_path,
):
    outside = tmp_path / "outside"
    outside.write_text("untouched\n")
    root = (
        a.repo()
        .with_committed_install()
        .with_symlink("script/context", outside)
        .build(tmp_path / "repo")
    )

    got = observe(root, "--areas", API_AND_WEB_AREAS)

    assert (blank_first_line(got), outside.read_text()) == (
        blank_first_line(second_install(exit_code=1, git_status=" T script/context\n")),
        "untouched\n",
    )


def test_a_read_only_repo_root_is_refused_even_when_the_stamp_is_current(tmp_path):
    root = tmp_path / "repo"
    try:
        a.repo().with_committed_install().with_read_only_root().build(root)

        got = observe(root, "--areas", API_AND_WEB_AREAS)
    finally:
        os.chmod(root, 0o755)

    assert blank_first_line(got) == blank_first_line(second_install(exit_code=1))
