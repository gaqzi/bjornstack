"""Black-box tests of an install into a directory it cannot write.

Black-box only, with no unit layer beneath it: the refusal is a test inside
an sh script, so the installer is run as a subprocess against a repo built
in tmp_path and the repo is read back. The file is small because the rule
is one refusal over three directories: the message must name the directory
the install could not write, and nothing may have been written.

The default state is an unwritable .beads/; the table holds the other rows:
an unwritable script/, a script/ that is writable but not searchable (mode
0o600), and an absent script/ under an unwritable root. An unwritable and an
unsearchable directory share one message, because the install needs both.
The last table is the same refusal on an upgrade: a repo stamped at R1 with
R2 current, whose .beads/ is read-only, exits 1 and changes no file, because
the upgrade renames its files into .beads/ too. There is no unsearchable row:
the stamp is then unreadable, so the install takes the fresh-install path.
"""

import os
from dataclasses import dataclass, replace

import pytest

from project_setup import a
from project_setup.installer import (
    API_AND_WEB_AREAS,
    install_with_areas,
    run_install_on_chain,
)
from project_setup.readback import (
    nothing_written,
    temp_files,
    tree_drift,
    tree_snapshot,
    written_state,
)


@dataclass(frozen=True)
class DirRefusal:
    refused: bool
    output_lines_naming_the_dir: tuple
    output_ends_nothing_was_written: bool
    temp_files: int
    written: object
    tree_drift: tuple


def dir_refusal(**overrides):
    return replace(
        DirRefusal(
            refused=True,
            output_lines_naming_the_dir=(
                "install: .beads/ is not writable and searchable by this user; nothing was written",
            ),
            output_ends_nothing_was_written=True,
            temp_files=0,
            written=nothing_written(),
            tree_drift=(),
        ),
        **overrides,
    )


@pytest.fixture
def repo_root(tmp_path):
    root = tmp_path / "repo"
    yield root
    # so pytest can remove the tmp dir
    for path in (root, root / ".beads", root / "script"):
        if path.is_dir():
            os.chmod(path, 0o755)


def install_into_unwritable_dir(root, start, dir_name):
    start.build(root)
    before = tree_snapshot(root)

    ran = install_with_areas(root)

    return DirRefusal(
        refused=ran.exit_code != 0,
        output_lines_naming_the_dir=tuple(
            line for line in ran.output.splitlines() if dir_name in line
        ),
        output_ends_nothing_was_written=ran.output.rstrip().endswith(
            "nothing was written"
        ),
        temp_files=temp_files(root),
        written=written_state(root),
        tree_drift=tree_drift(before, tree_snapshot(root)),
    )


def test_an_unwritable_beads_dir_is_refused_naming_it_before_anything_is_written(
    repo_root,
):
    got = install_into_unwritable_dir(
        repo_root, a.repo().with_read_only_directory(".beads"), ".beads/"
    )

    assert got == dir_refusal()


UNWRITABLE_DIRS = [
    pytest.param(
        a.repo().with_read_only_directory("script"),
        "script/",
        "install: script/ is not writable and searchable by this user; nothing was written",
        id="an existing script/ that is read-only",
    ),
    pytest.param(
        a.repo().with_unsearchable_directory("script"),
        "script/",
        "install: script/ is not writable and searchable by this user; nothing was written",
        id="an existing script/ that is writable but not searchable",
    ),
    pytest.param(
        a.repo().with_read_only_root(),
        "script/",
        "install: script/ cannot be created, repo root is not writable; nothing was written",
        id="an absent script/ under a read-only repo root",
    ),
]


@pytest.mark.parametrize("start, dir_name, line", UNWRITABLE_DIRS)
def test_an_install_that_cannot_write_script_is_refused_naming_it_before_anything_is_written(
    repo_root,
    start,
    dir_name,
    line,
):
    got = install_into_unwritable_dir(repo_root, start, dir_name)

    assert got == dir_refusal(output_lines_naming_the_dir=(line,))


@dataclass(frozen=True)
class UpgradeRefusal:
    exit_code: int
    output_lines_naming_the_dir: tuple
    output_ends_nothing_was_written: bool
    tree_drift: tuple


def upgrade_refusal(**overrides):
    return replace(
        UpgradeRefusal(
            exit_code=1,
            output_lines_naming_the_dir=(
                "install: .beads/ is not writable and searchable by this user; nothing was written",
            ),
            output_ends_nothing_was_written=True,
            tree_drift=(),
        ),
        **overrides,
    )


def test_an_upgrade_with_a_read_only_beads_dir_is_refused_naming_it_and_changes_no_file(
    tmp_path, repo_root
):
    chain = a.release_chain().with_current("R2").build(tmp_path / "releases")
    a.repo().with_release_installed(chain, "R1").build(repo_root)
    before = tree_snapshot(repo_root)
    original_mode = (repo_root / ".beads").stat().st_mode
    os.chmod(repo_root / ".beads", 0o555)

    ran = run_install_on_chain(repo_root, chain, "--areas", API_AND_WEB_AREAS)

    # writable again, so the tree can be read back; the mode is part of both snapshots
    os.chmod(repo_root / ".beads", original_mode)
    assert (
        UpgradeRefusal(
            ran.exit_code,
            tuple(line for line in ran.output.splitlines() if ".beads/" in line),
            ran.output.rstrip().endswith("nothing was written"),
            tree_drift(before, tree_snapshot(repo_root)),
        )
        == upgrade_refusal()
    )
