"""Black-box tests of script/install handing the formatter over to the repo.

Black-box only, with no unit layer beneath it: the installer is a sh script
with no functions to call, so its one entry point is the command line. Each
case installs the newest shipped release that ships script/fmt and
script/fmt.d/markdown (--release), changes what the case is about, then
updates to the current shipped release, which ships neither.

The update is one table over what the repo did to the two files, since none
of it matters to the outcome. The further update to a later release is a
case of its own, on a chain holding the current release and a child of it.
"""

from dataclasses import dataclass, replace

import pytest

from project_setup import a
from project_setup.a.release_chain import child_of_the_real_release
from project_setup.installer import (
    API_AND_WEB_AREAS,
    install_with_areas,
    run_install_on_chain,
)
from project_setup.readback import mode_of, stamp_json, stamp_release, text_of
from project_setup.scripts import release_dir

pytestmark = pytest.mark.slow

FMT, MARKDOWN = "script/fmt", "script/fmt.d/markdown"
OWN_TEXT = "#!/bin/sh\n# our own formatter\n"
NOTE = (
    "No action is needed: script/fmt and script/fmt.d/markdown now belong to the"
    " repo and are no longer updated by project-setup; an update leaves them as"
    " they are. bjornstack's shared script/fmt can replace them."
)


@dataclass(frozen=True)
class Handover:
    exit_code: int
    note_printed: bool
    stamp_release: str
    stamp_file_keys: tuple
    formatter_files_unchanged: bool


def handover(**overrides):
    """An update to the current release that left the formatter files alone."""
    return replace(
        Handover(
            exit_code=0,
            note_printed=True,
            stamp_release=release_dir().name,
            stamp_file_keys=(
                "script/context",
                "script/decisions",
                ".beads/PRIME.md#block",
                "CLAUDE.md#block",
            ),
            formatter_files_unchanged=True,
        ),
        **overrides,
    )


def contents_and_mode(path):
    """(text, mode) of the file, None when it is absent."""
    return (text_of(path), mode_of(path)) if path.exists() else None


def formatter_files(root):
    return tuple(contents_and_mode(root / relative) for relative in (FMT, MARKDOWN))


def observe(root):
    before = formatter_files(root)

    ran = install_with_areas(root)

    return Handover(
        exit_code=ran.exit_code,
        note_printed=NOTE in ran.output.splitlines(),
        stamp_release=stamp_release(root),
        stamp_file_keys=tuple(stamp_json(root)["files"]),
        formatter_files_unchanged=formatter_files(root) == before,
    )


@pytest.mark.parametrize(
    "change",
    [
        pytest.param(lambda repo: repo, id="both files are as installed"),
        pytest.param(
            lambda repo: repo.with_file_text(FMT, OWN_TEXT),
            id="the repo changed script/fmt",
        ),
        pytest.param(
            lambda repo: repo.with_file_text(MARKDOWN, OWN_TEXT),
            id="the repo changed script/fmt.d/markdown",
        ),
        pytest.param(
            lambda repo: repo.without_file(FMT),
            id="the repo removed script/fmt",
        ),
        pytest.param(
            lambda repo: repo.without_file(MARKDOWN),
            id="the repo removed script/fmt.d/markdown",
        ),
    ],
)
def test_an_update_from_the_formatter_release_leaves_its_files_and_drops_them_from_the_stamp(
    tmp_path, change
):
    root = change(a.repo().with_formatter_release_installed()).build(tmp_path / "repo")

    got = observe(root)

    assert got == handover()


@dataclass(frozen=True)
class FurtherUpdate:
    update_exit_code: int
    further_exit_code: int
    stamp_release: str
    fmt: object


def test_after_the_handover_a_further_update_to_a_later_release_succeeds(tmp_path):
    root = (
        a.repo()
        .with_formatter_release_installed()
        .with_file_text(FMT, OWN_TEXT)
        .build(tmp_path / "repo")
    )
    updated = install_with_areas(root)
    chain = tmp_path / "releases"
    chain.mkdir()
    child_of_the_real_release(chain)

    further = run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS)

    assert FurtherUpdate(
        updated.exit_code, further.exit_code, stamp_release(root), text_of(root / FMT)
    ) == FurtherUpdate(0, 0, "child", OWN_TEXT)
