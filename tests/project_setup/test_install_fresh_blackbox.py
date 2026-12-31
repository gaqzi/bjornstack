"""Black-box tests of script/install on a fresh bd init repo.

Black-box only, with no unit layer beneath it: the installer is a sh script
with no functions to call, so its one entry point is the command line. Each
case runs it as a subprocess against a repo built in tmp_path and reads the
repo back.

The expected values that name what the release ships (the release name, the
files map and the four sha256) are read from the shipped release.json and
releases/current, not written here: that file is the independent oracle the
installed files are compared against, and a literal copy would go stale
with every release.

The first three tests are a fresh install, read in full as one Installed
state, the same install where .tool-versions names no uv, and with
CLAUDE.md at mode 640. The last test runs
the installer as the skill runs it, from the repo with no --to.
"""

import hashlib
import json
import os
import re
from dataclasses import dataclass, replace

import pytest

from project_setup import a
from project_setup.a.beads_init import beads_section
from project_setup.installer import (
    API_AND_WEB_AREAS,
    install_with_areas,
    run_install_from,
)
from project_setup.readback import (
    block_between_markers,
    lines_equal,
    mode_of,
    temp_files,
    text_of,
)
from project_setup.scripts import release_dir

pytestmark = pytest.mark.slow

RELEASE = release_dir()
MANIFEST = json.loads((RELEASE / "release.json").read_text())["files"]
SHIPPED = RELEASE / "files"


@dataclass(frozen=True)
class Installed:
    beads_headings_before: int
    claude_mode_before: str
    exit_code: int
    output_starts_with_installed_release: bool
    stamp_release: str
    stamp_files: dict
    stamp_file_keys: tuple
    stamp_hashes_are_64_hex: bool
    script_context_is_the_releases: bool
    script_context_sha256: str
    script_decisions_is_the_releases: bool
    script_decisions_sha256: str
    script_decisions_is_executable: bool
    prime_block_is_the_releases: bool
    prime_block_sha256: str
    prime_block_headings: tuple
    prime_block_names_context_id: bool
    claude_block_is_the_releases: bool
    claude_block_sha256: str
    claude_block_first_line: str
    beads_section_unchanged: bool
    area_keys: tuple
    claude_mode_after: str
    temp_files: int
    formatter_paths: tuple
    formatter_notice_printed: bool


def installed(**overrides):
    return replace(
        Installed(
            beads_headings_before=1,
            claude_mode_before="-rw-r--r--",
            exit_code=0,
            output_starts_with_installed_release=True,
            stamp_release=RELEASE.name,
            stamp_files=MANIFEST,
            stamp_file_keys=(
                "script/context",
                "script/decisions",
                ".beads/PRIME.md#block",
                "CLAUDE.md#block",
            ),
            stamp_hashes_are_64_hex=True,
            script_context_is_the_releases=True,
            script_context_sha256=MANIFEST["script/context"],
            script_decisions_is_the_releases=True,
            script_decisions_sha256=MANIFEST["script/decisions"],
            script_decisions_is_executable=True,
            prime_block_is_the_releases=True,
            prime_block_sha256=MANIFEST[".beads/PRIME.md#block"],
            prime_block_headings=(
                "## Starting work",
                "## Where things go",
                "## Beads",
                "## Memories",
                "## Landing and pushing",
                "## Ending a session",
            ),
            prime_block_names_context_id=True,
            claude_block_is_the_releases=True,
            claude_block_sha256=MANIFEST["CLAUDE.md#block"],
            claude_block_first_line="## BEADS WITH DECISIONS",
            beads_section_unchanged=True,
            area_keys=("api", "web"),
            claude_mode_after="-rw-r--r--",
            temp_files=0,
            formatter_paths=(),
            formatter_notice_printed=False,
        ),
        **overrides,
    )


def sha256(text):
    return hashlib.sha256(text.encode()).hexdigest()


def same_bytes(installed_path, shipped_path):
    return installed_path.read_bytes() == shipped_path.read_bytes()


def install_and_observe(root, start):
    start.build(root)
    claude_before = text_of(root / "CLAUDE.md")
    mode_before = mode_of(root / "CLAUDE.md")

    ran = install_with_areas(root)

    stamp = json.loads((root / ".beads" / "workflow-project-setup.json").read_text())
    claude = text_of(root / "CLAUDE.md")
    prime_block = block_between_markers(text_of(root / ".beads" / "PRIME.md"))
    claude_block = block_between_markers(claude)
    areas = json.loads((root / ".beads" / "workflow-project-areas.json").read_text())
    return Installed(
        beads_headings_before=lines_equal(
            beads_section(claude_before), "## Beads Issue Tracker"
        ),
        claude_mode_before=mode_before,
        exit_code=ran.exit_code,
        output_starts_with_installed_release=ran.output.startswith("installed release"),
        stamp_release=stamp["release"],
        stamp_files=stamp["files"],
        stamp_file_keys=tuple(stamp["files"]),
        stamp_hashes_are_64_hex=all(
            re.fullmatch("[0-9a-f]{64}", stamp["files"][key])
            for key in (
                "script/context",
                "script/decisions",
                ".beads/PRIME.md#block",
                "CLAUDE.md#block",
            )
        ),
        script_context_is_the_releases=same_bytes(
            root / "script" / "context", SHIPPED / "script" / "context"
        ),
        script_context_sha256=sha256((root / "script" / "context").read_text()),
        script_decisions_is_the_releases=same_bytes(
            root / "script" / "decisions", SHIPPED / "script" / "decisions"
        ),
        script_decisions_sha256=sha256((root / "script" / "decisions").read_text()),
        script_decisions_is_executable=os.access(
            root / "script" / "decisions", os.X_OK
        ),
        prime_block_is_the_releases=prime_block
        == (SHIPPED / "PRIME.md.block").read_text(),
        prime_block_sha256=sha256(prime_block),
        prime_block_headings=tuple(
            line for line in prime_block.splitlines() if line.startswith("## ")
        ),
        prime_block_names_context_id="script/context <id>" in prime_block,
        claude_block_is_the_releases=claude_block
        == (SHIPPED / "CLAUDE.md.block").read_text(),
        claude_block_sha256=sha256(claude_block),
        claude_block_first_line=claude_block.splitlines()[0],
        beads_section_unchanged=beads_section(claude) == beads_section(claude_before),
        area_keys=tuple(areas["areas"]),
        claude_mode_after=mode_of(root / "CLAUDE.md"),
        temp_files=temp_files(root),
        formatter_paths=tuple(
            path for path in ("script/fmt", "script/fmt.d") if (root / path).exists()
        ),
        formatter_notice_printed="script/fmt installed" in ran.output,
    )


def test_a_fresh_install_writes_the_release_and_stamps_it(tmp_path):
    got = install_and_observe(tmp_path / "repo", a.repo())

    assert got == installed()


def test_a_fresh_install_succeeds_in_a_repo_whose_tool_versions_names_no_uv(tmp_path):
    got = install_and_observe(
        tmp_path / "repo", a.repo().with_tool_versions("python 3.12.0\n")
    )

    assert got == installed()


def test_an_install_keeps_the_mode_of_a_claude_md_at_640(tmp_path):
    got = install_and_observe(tmp_path / "repo", a.repo().with_claude_md_mode(0o640))

    assert got == installed(
        claude_mode_before="-rw-r-----", claude_mode_after="-rw-r-----"
    )


@dataclass(frozen=True)
class RootInstall:
    repo_stamp_before: object
    exit_code: int
    repo_stamp_release: str
    area_keys: tuple
    launch_stamp_before: object
    launch_stamp_after: object


def root_install(**overrides):
    return replace(
        RootInstall(
            repo_stamp_before=None,
            exit_code=0,
            repo_stamp_release=RELEASE.name,
            area_keys=("api", "web"),
            launch_stamp_before=None,
            launch_stamp_after=None,
        ),
        **overrides,
    )


def test_an_install_without_to_installs_into_the_working_directory_and_not_where_the_test_runs(
    tmp_path,
    monkeypatch,
):
    root = a.repo().build(tmp_path / "repo")
    launch = tmp_path / "launch"
    (launch / ".beads").mkdir(parents=True)
    monkeypatch.chdir(launch)
    stamp = root / ".beads" / "workflow-project-setup.json"
    launch_stamp = launch / ".beads" / "workflow-project-setup.json"
    repo_stamp_before = text_of(stamp)
    launch_stamp_before = text_of(launch_stamp)

    ran = run_install_from(root, "--areas", API_AND_WEB_AREAS)

    got = RootInstall(
        repo_stamp_before=repo_stamp_before,
        exit_code=ran.exit_code,
        repo_stamp_release=json.loads(stamp.read_text())["release"],
        area_keys=tuple(
            json.loads((root / ".beads" / "workflow-project-areas.json").read_text())[
                "areas"
            ]
        ),
        launch_stamp_before=launch_stamp_before,
        launch_stamp_after=text_of(launch_stamp),
    )
    assert got == root_install()
