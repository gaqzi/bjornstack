"""script/install on a new repo, as a maintainer's first run leaves it.

Black-box: a git repo holding a flake.nix and nothing of beads or Claude,
one area, a picked prefix and no backup remote. bd is the sh shim
(shims.fake_bd_env), so no database is made. The release is named in full:
this is the one case that says which release a new repo gets.
"""

from dataclasses import dataclass

import pytest

from project_setup import a
from project_setup.installer import run_install
from project_setup.readback import block_between_markers, stamp_release, text_of
from project_setup.shims import fake_bd_env, shared_home

pytestmark = pytest.mark.slow

RELEASE = "19dbddb55a34fac82dc72db01f08bb177867e87f5ba47d9d6cf9802c691e0128"


@dataclass(frozen=True)
class NewRepo:
    exit_code: int
    written: tuple
    blocks: tuple
    stamp_release: str


def new_repo_install(tmp_path):
    root = (
        a.repo()
        .without_beads_dir()
        .without_claude_md()
        .without_settings()
        .without_tool_versions()
        .with_git_repo()
        .build(tmp_path / "repo")
    )
    areas = a.areas().with_area("billing", dirs=["src/billing/"]).text()

    ran = run_install(
        root,
        *("--areas", areas, "--prefix", "sh", "--remote", "skip"),
        env=fake_bd_env(tmp_path, shared_home(tmp_path)),
    )

    return NewRepo(
        exit_code=ran.exit_code,
        written=tuple(
            path
            for path in ("script/context", "script/decisions")
            if (root / path).is_file()
        ),
        blocks=tuple(
            path
            for path in (".beads/PRIME.md", "CLAUDE.md")
            if block_between_markers(text_of(root / path))
        ),
        stamp_release=stamp_release(root),
    )


def test_a_new_repo_gets_the_scripts_both_blocks_and_a_stamp_of_the_release(tmp_path):
    got = new_repo_install(tmp_path)

    assert got == NewRepo(
        exit_code=0,
        written=("script/context", "script/decisions"),
        blocks=(".beads/PRIME.md", "CLAUDE.md"),
        stamp_release=RELEASE,
    )
