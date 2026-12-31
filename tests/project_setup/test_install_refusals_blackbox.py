"""Black-box tests of what script/install refuses to do.

Black-box only, with no unit layer beneath it: the refusals are tests inside
an sh script, so the installer is run as a subprocess against a repo built
in tmp_path and the repo (and, for symlinks, the place the link points at)
is read back.

Four groups. Arguments the installer rejects (exit 2, nothing written).
A managed path that is a symlink out of the repo (refused, the outside
left alone, CLAUDE.md as it was). A CLAUDE.md or repo root the installer
cannot write (refused before its first write). A stamp that is not a
regular file this user can read and write (refused before its first write;
a FIFO stamp must not hang the installer).

Each group starts with its invariant test (its default state); the tables
hold the other rows. The release name for the --release row is read from
releases/current.
"""

import os
from dataclasses import dataclass, replace

import pytest

from project_setup import a
from project_setup.installer import API_AND_WEB_AREAS, install_with_areas, run_install
from project_setup.readback import (
    lines_holding,
    nothing_written,
    temp_files,
    text_of,
    tree_drift,
    tree_snapshot,
    written_state,
)
from project_setup.scripts import release_dir

CURRENT_RELEASE = release_dir().name
# the last release that keeps its stamp and areas file under .beads/
OLD_NAMES_RELEASE = "590baeff753acc1fa286f4fcdc03ca58c99f70b369092d404979174546e0f1e1"
STAMP_PATH = ".bjornstack/project-setup.json"
STAMP = tuple(STAMP_PATH.split("/"))


@dataclass(frozen=True)
class Refusal:
    stamp_before: object
    exit_code: int
    output_names_areas: bool
    output_holds_needle: bool
    written: object


def refusal(**overrides):
    return replace(
        Refusal(
            stamp_before=None,
            exit_code=2,
            output_names_areas=True,
            output_holds_needle=True,
            written=nothing_written(),
        ),
        **overrides,
    )


def refused_install(root, args, needle):
    a.repo().build(root)
    stamp_before = text_of(root.joinpath(*STAMP))

    ran = run_install(root, *args)

    return Refusal(
        stamp_before=stamp_before,
        exit_code=ran.exit_code,
        output_names_areas="--areas" in ran.output,
        output_holds_needle=needle in ran.output,
        written=written_state(root),
    )


def test_an_install_with_areas_that_is_not_json_is_refused_and_writes_nothing(tmp_path):
    got = refused_install(tmp_path / "repo", ("--areas", "not json"), "parse error")

    assert got == refusal()


REFUSED_ARGUMENTS = [
    pytest.param(
        ("--areas", '{"areas":["api"]}'),
        "is an object",
        id="with --areas whose areas is not an object",
    ),
    pytest.param(
        ("--areas", '{"areas":{"A b":{"loads":[],"rules":[],"dirs":[]}}}'),
        "A b",
        id="with an area key outside the allowed pattern",
    ),
    pytest.param(
        ("--areas", '{"areas":{"":{},"\\n":{}}}'),
        '""',
        id="with an empty key and a newline key",
    ),
    pytest.param(
        ("--areas", '{"areas":{"Billing":{"loads":[],"rules":[],"dirs":[]}}}'),
        "Billing",
        id="with an area key that starts with a capital",
    ),
    pytest.param((), "--areas", id="without --areas, with only --to"),
    pytest.param(
        ("--release", CURRENT_RELEASE),
        "--areas",
        id="without --areas, with --to and the current --release",
    ),
]


@pytest.mark.parametrize("args, needle", REFUSED_ARGUMENTS)
def test_an_install_with_arguments_it_rejects_names_the_cause_and_writes_nothing(
    tmp_path,
    args,
    needle,
):
    got = refused_install(tmp_path / "repo", args, needle)

    assert got == refusal()


REFUSED_RELEASES = [
    pytest.param(
        ("--areas", API_AND_WEB_AREAS, "--release"),
        "--release needs a release name",
        refusal(output_names_areas=False),
        id="--release without a name",
    ),
    pytest.param(
        ("--areas", API_AND_WEB_AREAS, "--release", "nope"),
        "release nope not found",
        refusal(exit_code=1, output_names_areas=False),
        id="--release naming a release that does not exist",
    ),
]


@pytest.mark.parametrize("args, needle, want", REFUSED_RELEASES)
def test_an_install_with_a_release_argument_it_cannot_use_names_the_cause_and_writes_nothing(
    tmp_path,
    args,
    needle,
    want,
):
    got = refused_install(tmp_path / "repo", args, needle)

    assert got == want


OUTSIDE_TEXT = "outside, untouched\n"


@dataclass(frozen=True)
class FileLink:
    refused: bool
    outside_file: str
    claude_md: object


def file_link(**overrides):
    return replace(
        FileLink(
            refused=True, outside_file=OUTSIDE_TEXT, claude_md=a.bd_init_claude_md()
        ),
        **overrides,
    )


@dataclass(frozen=True)
class DirLink:
    refused: bool
    outside_entries: int
    claude_md: object


def dir_link(**overrides):
    return replace(
        DirLink(refused=True, outside_entries=0, claude_md=a.bd_init_claude_md()),
        **overrides,
    )


def install_through_file_link(tmp_path, relative):
    outside = tmp_path / "outside"
    outside.write_text(OUTSIDE_TEXT)
    root = a.repo().with_symlink(relative, outside).build(tmp_path / "repo")

    ran = install_with_areas(root)

    return FileLink(
        refused=ran.exit_code != 0,
        outside_file=outside.read_text(),
        claude_md=text_of(root / "CLAUDE.md"),
    )


def install_through_dir_link(tmp_path, relative):
    outside = tmp_path / "outside"
    outside.mkdir()
    root = a.repo().with_symlink(relative, outside).build(tmp_path / "repo")

    ran = install_with_areas(root)

    return DirLink(
        refused=ran.exit_code != 0,
        outside_entries=len(list(outside.iterdir())),
        claude_md=text_of(root / "CLAUDE.md"),
    )


def test_an_install_refuses_when_script_context_is_a_symlink_to_a_file_outside_the_repo(
    tmp_path,
):
    got = install_through_file_link(tmp_path, "script/context")

    assert got == file_link()


FILE_LINKS = [
    pytest.param("script/decisions", file_link(), id="script/decisions"),
    pytest.param(".beads/PRIME.md", file_link(), id=".beads/PRIME.md"),
    pytest.param(
        ".bjornstack/project-areas.json",
        file_link(),
        id=".bjornstack/project-areas.json",
    ),
    pytest.param(
        ".bjornstack/project-setup.json",
        file_link(),
        id=".bjornstack/project-setup.json",
    ),
    pytest.param(".beads/config.yaml", file_link(), id=".beads/config.yaml"),
    pytest.param(".claude/settings.json", file_link(), id=".claude/settings.json"),
    # CLAUDE.md is the link itself, so reading it reads the outside file
    pytest.param("CLAUDE.md", file_link(claude_md=OUTSIDE_TEXT), id="CLAUDE.md"),
]


@pytest.mark.parametrize("relative, want", FILE_LINKS)
def test_an_install_refuses_when_a_managed_file_is_a_symlink_to_a_file_outside_the_repo(
    tmp_path,
    relative,
    want,
):
    got = install_through_file_link(tmp_path, relative)

    assert got == want


DIR_LINKS = [
    pytest.param("script", dir_link(), id="script"),
    pytest.param(".beads", dir_link(), id=".beads"),
    pytest.param(".claude", dir_link(), id=".claude"),
]


@pytest.mark.parametrize("relative, want", DIR_LINKS)
def test_an_install_refuses_when_a_managed_directory_is_a_symlink_to_a_directory_outside_the_repo(
    tmp_path,
    relative,
    want,
):
    got = install_through_dir_link(tmp_path, relative)

    assert got == want


@pytest.mark.parametrize(
    "relative",
    [".beads/workflow-project-areas.json", ".beads/workflow-project-setup.json"],
)
def test_an_update_refuses_when_an_old_record_is_a_symlink_to_a_file_outside_the_repo(
    tmp_path, relative
):
    areas = a.areas_file("api", "web")
    root = a.repo().with_release_set_up(OLD_NAMES_RELEASE, areas).build(
        tmp_path / "repo"
    )
    # moved, so that an update reading through the link would go ahead
    outside = tmp_path / "outside"
    (root / relative).rename(outside)
    (root / relative).symlink_to(outside)
    before = tree_snapshot(root)

    ran = run_install(root, "--areas", areas)

    assert (
        ran.exit_code,
        f"{root}/{relative} is a symlink" in ran.output,
        tree_drift(before, tree_snapshot(root)),
    ) == (1, True, ())


@dataclass(frozen=True)
class Unwritable:
    claude_md_kind: str
    root_writable: bool
    script_dir_writable: bool
    beads_dir_writable: bool
    refused: bool
    output_lines_naming_claude_md: int
    temp_files: int
    written: object


def unwritable(**overrides):
    return replace(
        Unwritable(
            claude_md_kind="read-only-file",
            root_writable=True,
            script_dir_writable=True,
            beads_dir_writable=True,
            refused=True,
            output_lines_naming_claude_md=1,
            temp_files=0,
            written=nothing_written(),
        ),
        **overrides,
    )


def claude_md_kind(root):
    path = root / "CLAUDE.md"
    if path.is_dir():
        return "directory"
    if not path.exists():
        return "absent"
    return "writable-file" if os.access(path, os.W_OK) else "read-only-file"


@pytest.fixture
def repo_root(tmp_path):
    root = tmp_path / "repo"
    yield root
    # so pytest can remove the tmp dir
    os.chmod(root, 0o755)
    if (root / "CLAUDE.md").is_file():
        os.chmod(root / "CLAUDE.md", 0o644)


def install_unwritable(root, start):
    start.build(root)
    kind = claude_md_kind(root)
    root_writable = os.access(root, os.W_OK)
    script_dir_writable = os.access(root / "script", os.W_OK)
    beads_dir_writable = os.access(root / ".beads", os.W_OK)

    ran = install_with_areas(root)

    return Unwritable(
        claude_md_kind=kind,
        root_writable=root_writable,
        script_dir_writable=script_dir_writable,
        beads_dir_writable=beads_dir_writable,
        refused=ran.exit_code != 0,
        output_lines_naming_claude_md=lines_holding(ran.output, "CLAUDE.md"),
        temp_files=temp_files(root),
        written=written_state(root),
    )


def test_a_read_only_claude_md_is_refused_before_anything_is_written(repo_root):
    got = install_unwritable(
        repo_root, a.repo().with_script_dir().with_read_only_claude_md()
    )

    assert got == unwritable()


UNWRITABLE = [
    pytest.param(
        a.repo().with_script_dir().with_claude_md_directory(),
        unwritable(claude_md_kind="directory", written=nothing_written(claude_md=None)),
        id="a CLAUDE.md that is a directory is refused before anything is written",
    ),
    pytest.param(
        a.repo().with_script_dir().with_read_only_root(),
        unwritable(claude_md_kind="writable-file", root_writable=False),
        id="a read-only repo root is refused before anything is written",
    ),
]


@pytest.mark.parametrize("start, want", UNWRITABLE)
def test_an_install_that_cannot_write_claude_md_is_refused_before_its_first_write(
    repo_root,
    start,
    want,
):
    got = install_unwritable(repo_root, start)

    assert got == want


@dataclass(frozen=True)
class StampRefusal:
    exit_code: int
    output_lines_naming_stamp: int
    no_valid_release_line_printed: bool
    keys_listed: bool
    output_ends_nothing_was_written: bool
    temp_files: int
    written: object


def stamp_refusal(**overrides):
    return replace(
        StampRefusal(
            exit_code=1,
            output_lines_naming_stamp=1,
            no_valid_release_line_printed=False,
            keys_listed=False,
            output_ends_nothing_was_written=True,
            temp_files=0,
            written=nothing_written(stamp_file=True),
        ),
        **overrides,
    )


NO_VALID_RELEASE = "refusing: .bjornstack/project-setup.json holds no valid release; nothing was written"


def no_valid_release(**overrides):
    """A stamp that exists but names no release: refused with its own line, no key listing, nothing written."""
    return stamp_refusal(no_valid_release_line_printed=True, **overrides)


def install_over_stamp(root, start):
    start.build(root)

    ran = install_with_areas(root)

    return StampRefusal(
        exit_code=ran.exit_code,
        output_lines_naming_stamp=lines_holding(ran.output, STAMP[1]),
        no_valid_release_line_printed=NO_VALID_RELEASE in ran.output.splitlines(),
        keys_listed="these differ" in ran.output,
        output_ends_nothing_was_written=ran.output.rstrip().endswith(
            "nothing was written"
        ),
        temp_files=temp_files(root),
        written=written_state(root),
    )


def test_a_read_only_stamp_is_refused_before_anything_is_written(repo_root):
    got = install_over_stamp(
        repo_root, a.repo().with_read_only_file(STAMP_PATH, "{}\n")
    )

    assert got == stamp_refusal()


UNUSABLE_STAMPS = [
    pytest.param(
        a.repo().with_fifo(STAMP_PATH),
        stamp_refusal(),
        id="a stamp that is a FIFO is refused without reading it",
    ),
    pytest.param(
        a.repo().with_directory(STAMP_PATH),
        stamp_refusal(),
        id="a stamp that is a directory is refused before anything is written",
    ),
]


@pytest.mark.parametrize("start, want", UNUSABLE_STAMPS)
def test_an_install_over_a_stamp_that_is_not_a_usable_file_is_refused_before_its_first_write(
    repo_root,
    start,
    want,
):
    got = install_over_stamp(repo_root, start)

    assert got == want


NO_RELEASE_STAMPS = [
    pytest.param(
        a.repo().with_file_text(STAMP_PATH, "{bad\n"), id="a stamp that is not JSON"
    ),
    pytest.param(
        a.repo().with_file_text(STAMP_PATH, '{"files": {}}\n'),
        id="a stamp with no release",
    ),
    pytest.param(
        a.repo().with_file_text(STAMP_PATH, '{"release": "", "files": {}}\n'),
        id="a stamp with an empty release",
    ),
]


@pytest.mark.parametrize("start", NO_RELEASE_STAMPS)
def test_a_stamp_that_exists_but_names_no_release_is_refused_and_is_not_a_fresh_install(
    repo_root, start
):
    got = install_over_stamp(repo_root, start)

    assert got == no_valid_release()
