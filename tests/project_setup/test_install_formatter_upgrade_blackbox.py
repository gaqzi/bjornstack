"""Black-box tests of script/install bringing the formatter files of a stamped repo current.

Black-box only, with no unit layer beneath it: the installer is a sh script
with no functions to call, so its one entry point is the command line. Each
case writes a two-release chain (R1 <- R2, R2 current, both shipping
script/fmt and script/fmt.d/markdown unless the case says otherwise) into
the test's tmp dir, builds a repo stamped at R1 without using the installer,
runs the installer through PROJECT_SETUP_RELEASES, and reads the repo back
as one FormatterUpgrade.

An upgrade rewrites every shipped file its stamp lists, the formatter files
included, and checks them against the stamp first, as it does script/context.
The four cases: the upgrade that rewrites them (the invariant); an edited
script/fmt, refused before anything is written; a stamp with no formatter
key, which gets no formatter; and a write of script/fmt.d/markdown that
fails after the earlier writes went through, which leaves every file at the
stamp's release. The first two are the black-box pair for the boundary; the
third and fourth are different rules (what the stamp lists, restore), so
they are cases of their own, not rows of a table.
"""

import os
import shutil
from dataclasses import dataclass, replace

import pytest

from project_setup import a
from project_setup.a.release_chain import (
    context_of,
    decisions_of,
    fmt_of,
    markdown_of,
    sha256_of,
)
from project_setup.installer import API_AND_WEB_AREAS, run_install_on_chain
from project_setup.readback import (
    refusal_keys,
    stamp_json,
    stamp_release,
    text_of,
    tree_drift,
    tree_snapshot,
)

pytestmark = pytest.mark.slow

REFUSAL = "refusing: these differ from release R1:"
REFUSAL_START = "refusing: these differ from release "
FMT, MARKDOWN = "script/fmt", "script/fmt.d/markdown"


@dataclass(frozen=True)
class FormatterUpgrade:
    exit_code: int
    refusal_printed: bool
    differing: tuple
    restored_to_r1_said: bool
    stamp_release: str
    stamp_hashes: tuple
    context: object
    decisions: object
    fmt: object
    markdown: object
    drift: tuple


def formatter_upgrade(**overrides):
    """A repo at R1 whose stamp lists the formatter, after an upgrade that went through to R2."""
    return replace(
        FormatterUpgrade(
            exit_code=0,
            refusal_printed=False,
            differing=(),
            restored_to_r1_said=False,
            stamp_release="R2",
            stamp_hashes=(sha256_of(fmt_of("R2")), sha256_of(markdown_of("R2"))),
            context=context_of("R2"),
            decisions=decisions_of("R2"),
            fmt=fmt_of("R2"),
            markdown=markdown_of("R2"),
            drift=(
                "repo/.beads/PRIME.md",
                "repo/.beads/workflow-project-setup.json",
                "repo/CLAUDE.md",
                "repo/script/context",
                "repo/script/decisions",
                "repo/script/fmt",
                "repo/script/fmt.d/markdown",
            ),
        ),
        **overrides,
    )


def at_r1(**overrides):
    """Every file the stamp lists is still R1's and the stamp still names R1."""
    return formatter_upgrade(
        **{
            "stamp_release": "R1",
            "stamp_hashes": (sha256_of(fmt_of("R1")), sha256_of(markdown_of("R1"))),
            "context": context_of("R1"),
            "decisions": decisions_of("R1"),
            "fmt": fmt_of("R1"),
            "markdown": markdown_of("R1"),
            "drift": (),
            **overrides,
        }
    )


def stamped_at_r1_with_the_formatter(tmp_path):
    chain = (
        a.release_chain()
        .with_current("R2")
        .with_formatter("R1", "R2")
        .build(tmp_path / "releases")
    )
    repo = (
        a.repo()
        .with_release_installed(chain, "R1")
        .with_formatter_installed(chain, "R1")
    )
    return chain, repo


def observe(root, chain, env=None):
    before = tree_snapshot(root)

    ran = run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS, env=env)

    files = stamp_json(root)["files"]
    return FormatterUpgrade(
        exit_code=ran.exit_code,
        refusal_printed=REFUSAL in ran.output.splitlines(),
        differing=refusal_keys(ran.output, REFUSAL),
        restored_to_r1_said="the repo was restored to release R1" in ran.output,
        stamp_release=stamp_release(root),
        stamp_hashes=(files.get(FMT), files.get(MARKDOWN)),
        context=text_of(root / "script" / "context"),
        decisions=text_of(root / "script" / "decisions"),
        fmt=text_of(root / FMT),
        markdown=text_of(root / MARKDOWN),
        drift=tree_drift(before, tree_snapshot(root)),
    )


def test_an_upgrade_rewrites_the_formatter_files_its_stamp_lists(tmp_path):
    chain, repo = stamped_at_r1_with_the_formatter(tmp_path)
    root = repo.build(tmp_path / "repo")

    got = observe(root, chain)

    assert got == formatter_upgrade()


def test_an_edited_script_fmt_is_refused_before_anything_is_written(tmp_path):
    chain, repo = stamped_at_r1_with_the_formatter(tmp_path)
    root = repo.with_file_text(FMT, fmt_of("R1") + "echo local\n").build(
        tmp_path / "repo"
    )

    got = observe(root, chain)

    assert got == at_r1(
        exit_code=1,
        refusal_printed=True,
        differing=(FMT,),
        fmt=fmt_of("R1") + "echo local\n",
    )


def test_a_stamp_that_lists_no_formatter_key_gets_no_formatter(tmp_path):
    chain = (
        a.release_chain()
        .with_current("R2")
        .with_formatter("R2")
        .build(tmp_path / "releases")
    )
    root = a.repo().with_release_installed(chain, "R1").build(tmp_path / "repo")

    got = observe(root, chain)

    assert got == formatter_upgrade(
        stamp_hashes=(None, None),
        fmt=None,
        markdown=None,
        drift=(
            "repo/.beads/PRIME.md",
            "repo/.beads/workflow-project-setup.json",
            "repo/CLAUDE.md",
            "repo/script/context",
            "repo/script/decisions",
        ),
    )


def cat_failing_on_shipped_markdown(tmp_path):
    """An env whose PATH starts with a cat that fails when handed R2's script/fmt.d/markdown and runs the real one otherwise."""
    shim = tmp_path / "cat-shim"
    shim.mkdir()
    (shim / "cat").write_text(
        "#!/bin/sh\n"
        'case "$1" in */R2/files/script/fmt.d/markdown) exit 1;; esac\n'
        f"exec '{shutil.which('cat')}' \"$@\"\n"
    )
    (shim / "cat").chmod(0o755)
    return {"PATH": f"{shim}:{os.environ['PATH']}"}


def test_a_failed_write_of_script_fmt_d_markdown_leaves_every_file_at_the_stamps_release(
    tmp_path,
):
    chain, repo = stamped_at_r1_with_the_formatter(tmp_path)
    root = repo.build(tmp_path / "repo")

    got = observe(root, chain, env=cat_failing_on_shipped_markdown(tmp_path))

    assert replace(got, drift=()) == at_r1(exit_code=1, restored_to_r1_said=True)


FMT_D = "script/fmt.d"
LINK_REFUSAL = "is a symlink; refusing to write through it"
UNWRITABLE_REFUSAL = (
    "install: script/fmt.d must be a directory this user can write to and search; "
    "nothing was written"
)


@dataclass(frozen=True)
class FmtDirRefusal:
    exit_code: int
    refusal_said: bool
    stamp_release: str
    drift: tuple
    outside_markdown: object


def fmt_dir_refusal(**overrides):
    """An upgrade refused before its first write, nothing in the repo changed."""
    return replace(
        FmtDirRefusal(
            exit_code=1,
            refusal_said=True,
            stamp_release="R1",
            drift=(),
            outside_markdown=None,
        ),
        **overrides,
    )


def fmt_d_moved_outside(tmp_path):
    """After the build, script/fmt.d is a symlink to a directory outside the repo that holds R1's markdown."""

    def move_out(root):
        outside = tmp_path / "outside"
        shutil.move(root / FMT_D, outside)
        (root / FMT_D).symlink_to(outside)

    return move_out


def read_only_fmt_d(root):
    (root / FMT_D).chmod(0o555)


FMT_D_REFUSALS = [
    pytest.param(
        LINK_REFUSAL,
        fmt_d_moved_outside,
        fmt_dir_refusal(outside_markdown=markdown_of("R1")),
        id="a symlink to a directory outside the repo",
    ),
    pytest.param(
        UNWRITABLE_REFUSAL,
        lambda tmp_path: read_only_fmt_d,
        fmt_dir_refusal(),
        id="a directory this user cannot write to",
    ),
]


@pytest.mark.parametrize("message, break_fmt_d, want", FMT_D_REFUSALS)
def test_an_upgrade_refuses_before_writing_when_script_fmt_d_cannot_be_written_into(
    tmp_path, message, break_fmt_d, want
):
    chain, repo = stamped_at_r1_with_the_formatter(tmp_path)
    root = repo.build(tmp_path / "repo")
    break_fmt_d(tmp_path)(root)
    before = tree_snapshot(root)

    ran = run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS)

    outside = tmp_path / "outside" / "markdown"
    assert (
        FmtDirRefusal(
            exit_code=ran.exit_code,
            refusal_said=message in ran.output,
            stamp_release=stamp_release(root),
            drift=tree_drift(before, tree_snapshot(root)),
            outside_markdown=text_of(outside),
        )
        == want
    ), (
        "expected script/fmt.d refused before any write, repo and outside target untouched"
    )
