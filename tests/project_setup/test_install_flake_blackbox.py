"""Black-box tests of script/install refusing a repo with no flake.nix.

Black-box only, with no unit layer beneath it: the installer is a sh script
with no functions to call, so its one entry point is the command line. The
current release's scripts start through nix develop in their #! line, which
needs a flake, so install refuses a repo without one before its first write,
on a fresh repo and on an upgrade alike. A release whose scripts start with
python3 needs no flake. That install goes ahead with a flake is covered by
the other install tests, whose repos have one.
"""

from dataclasses import dataclass

import pytest

from project_setup import a
from project_setup.installer import API_AND_WEB_AREAS, run_install
from project_setup.readback import git_status, stamp_release

pytestmark = pytest.mark.slow

PYTHON3_RELEASE = "cc90fe3abfe352445e5ff8d6f0a34b1cefcb241e8b0a208ce666b59f59309792"
REFUSAL = (
    "refusing: no flake.nix at the repo root; script/context and script/decisions"
    " run through nix develop; add a flake.nix with a default dev shell that has"
    " python3, then run install again; nothing was written\n"
)


@dataclass(frozen=True)
class Installed:
    exit_code: int
    output: str
    git_status: str
    stamp_release: object


def read_stamp(root):
    try:
        return stamp_release(root)
    except FileNotFoundError:
        return None


def install(root, *args):
    ran = run_install(root, "--areas", API_AND_WEB_AREAS, *args)
    return Installed(ran.exit_code, ran.output, git_status(root), read_stamp(root))


def repo_without_flake(tmp_path):
    return a.repo().without_flake().with_everything_committed().build(tmp_path / "repo")


def test_a_fresh_repo_with_no_flake_is_refused_and_nothing_is_written(tmp_path):
    root = repo_without_flake(tmp_path)

    got = install(root)

    assert got == Installed(1, REFUSAL, "", None)


def test_an_upgrade_with_no_flake_is_refused_and_keeps_its_release(tmp_path):
    root = repo_without_flake(tmp_path)
    before = install(root, "--release", PYTHON3_RELEASE)

    got = install(root)

    assert (before.exit_code, before.stamp_release) == (0, PYTHON3_RELEASE)
    assert got == Installed(1, REFUSAL, before.git_status, PYTHON3_RELEASE)
