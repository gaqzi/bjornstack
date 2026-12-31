"""Static unit tests of the current release: its name and its release.json.

Static: these read the shipped release from the skill directory and start no
process. They prove that the release is named by the hash of its shipped
files, that release.json holds the manifest a release must have, and that
the current release follows the first one.

The shipped-files test has one oracle read from disk, on purpose: the name
in releases/current is what the release must hash to, so it is the thing
that test compares against. Everything else is a literal. The rule
(a "#block" key names files/<basename>.block, the keys and files are counted
before the hash so an empty current or a missing file fails) is a pure
function tested over small inline literals where it has a branch.
"""

import hashlib
import json
from dataclasses import dataclass
from pathlib import PurePosixPath

import pytest

from project_setup.scripts import (
    REPO_ROOT,
    SKILL_DIR,
    release_dir,
)

EMPTY_SHA = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
ONE_TWO_SHA = "25b6746d5172ed6352966a013d93ac846e1110d5a25e8f183b5931f4688842a1"
ONE_SHA = "7692c3ad3540bb803c020b3aee66cd8887123234ea0c6e7143c0add73ff431ed"
FIRST_RELEASE = "200381abbcb4438b34e9c135e82ec62cf8c25694ad9c11f4947de4a3866cb4f3"
HANDOVER_NOTE = (
    "No action is needed: script/fmt and script/fmt.d/markdown now belong to the"
    " repo and are no longer updated by project-setup; an update leaves them as"
    " they are. bjornstack's shared script/fmt can replace them."
)
FLAKE_RELEASE = "3f2465c0caab064918e0e857318f3d9be888896109e973bdecd94bcb46eaf1fb"
HANDOVER_RELEASE = "f7f790f8334dab8506c471969632b4339f379008ec17e3e030188658543dd98b"
PREVIOUS_RELEASE = "cc90fe3abfe352445e5ff8d6f0a34b1cefcb241e8b0a208ce666b59f59309792"
KEYS = [
    "script/context",
    "script/decisions",
    ".beads/PRIME.md#block",
    "CLAUDE.md#block",
]


@dataclass(frozen=True)
class Shipped:
    keys_read: int
    files_found: int
    name: str


def shipped_path(key):
    stem = key.removesuffix("#block")
    if stem != key:
        return f"files/{PurePosixPath(stem).name}.block"
    return f"files/{key}"


def shipped(keys, read):
    """read(path) returns the file's bytes, or None when it is missing."""
    contents = [read(shipped_path(key)) for key in keys]
    present = [c for c in contents if c is not None]
    return Shipped(
        len(keys), len(present), hashlib.sha256(b"".join(present)).hexdigest()
    )


def release_manifest():
    return json.loads((release_dir() / "release.json").read_text())


def read_from_release(path):
    file = release_dir() / path
    return file.read_bytes() if file.is_file() else None


@dataclass(frozen=True)
class Manifest:
    from_present_and_null: bool
    note_is_nonempty_string: bool
    has_migrate_file: bool
    note_with_possessive: int
    note_without_possessive: int


def manifest_state(manifest, migrate_exists):
    note = manifest.get("note")
    has_note = isinstance(note, str) and len(note) > 0
    text = note if has_note else ""
    return Manifest(
        from_present_and_null="from" in manifest and manifest["from"] is None,
        note_is_nonempty_string=has_note,
        has_migrate_file=migrate_exists,
        note_with_possessive=text.count("areas' current decisions"),
        note_without_possessive=text.count("areas current decisions"),
    )


@pytest.mark.parametrize(
    "key, want",
    [
        pytest.param(
            "script/context",
            "files/script/context",
            id="a plain key is the file under files",
        ),
        pytest.param(
            ".beads/PRIME.md#block",
            "files/PRIME.md.block",
            id="a block key is the basename with .block",
        ),
    ],
)
def test_shipped_path_maps_a_key_to_its_file(key, want):
    assert shipped_path(key) == want


def test_shipped_hashes_the_files_in_key_order():
    files = {"files/b": b"one", "files/a": b"two"}

    got = shipped(["b", "a"], files.get)

    assert got == Shipped(2, 2, ONE_TWO_SHA)


def test_shipped_counts_a_missing_file_as_not_found():
    got = shipped(["a", "b"], {"files/a": b"one"}.get)

    assert got == Shipped(2, 1, ONE_SHA)


def test_shipped_of_no_keys_reads_zero_keys():
    got = shipped([], {}.get)

    assert got == Shipped(0, 0, EMPTY_SHA)


def test_the_release_name_is_the_sha256_of_its_shipped_files_in_key_order():
    current = (SKILL_DIR / "releases" / "current").read_text().strip()

    got = shipped(list(release_manifest()["files"]), read_from_release)

    assert got == Shipped(4, 4, current)


def test_the_manifest_state_of_a_first_release_with_a_note():
    manifest = {"from": None, "note": "its areas' current decisions"}

    got = manifest_state(manifest, migrate_exists=False)

    assert got == Manifest(True, True, False, 1, 0)


def test_the_manifest_state_without_from_is_not_null_from():
    got = manifest_state({"note": "x"}, migrate_exists=False)

    assert got == Manifest(False, True, False, 0, 0)


def test_the_current_release_has_a_predecessor_a_note_and_no_migrate_file():
    got = manifest_state(release_manifest(), (release_dir() / "migrate").exists())

    assert got == Manifest(False, True, False, 0, 0)


def test_the_current_release_follows_the_previous_release():
    got = release_manifest()["from"]

    assert got == PREVIOUS_RELEASE


def test_the_handover_release_note_says_the_formatter_now_belongs_to_the_repo():
    handover_release = SKILL_DIR / "releases" / HANDOVER_RELEASE

    got = json.loads((handover_release / "release.json").read_text())["note"]

    assert got == HANDOVER_NOTE


def test_the_first_release_has_no_predecessor_and_a_possessive_note():
    first = SKILL_DIR / "releases" / FIRST_RELEASE

    got = manifest_state(
        json.loads((first / "release.json").read_text()),
        (first / "migrate").exists(),
    )

    assert got == Manifest(True, True, False, 1, 0)


def test_the_current_release_ships_its_files_in_this_order():
    got = list(release_manifest()["files"])

    assert got == KEYS


@pytest.mark.parametrize("name", ["script/context", "script/decisions"])
def test_the_release_ships_the_repos_script_byte_for_byte(name):
    got = read_from_release(f"files/{name}")

    assert got == (REPO_ROOT / name).read_bytes()


def test_the_flake_release_note_names_the_marker_line_to_add_by_hand():
    flake_release = SKILL_DIR / "releases" / FLAKE_RELEASE

    got = json.loads((flake_release / "release.json").read_text())["note"]

    assert got == (
        "Breaking release, with one manual step in a project that has a"
        ' flake.nix: add a line FLAKE_DEV_SHELL = "<name>"; to its dev shell;'
        " install refuses until it is there. The shipped scripts then re-run"
        " themselves through nix develop when started outside that shell. A"
        " project with no flake.nix runs them as before."
    )


def test_this_repos_stamp_names_the_current_release():
    current = (SKILL_DIR / "releases" / "current").read_text().strip()

    got = json.loads(
        (REPO_ROOT / ".beads" / "workflow-project-setup.json").read_text()
    )["release"]

    assert got == current
