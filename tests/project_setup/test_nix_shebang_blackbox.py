"""The #! line of the shipped script/context and script/decisions, black-box.

The #! line starts each script through nix develop, so it runs with the
tools of the project's flake from any shell. It is tested as the shell sees
it: the current release's copy, run by path as an executable with a fake nix
as the only tool on PATH. There is no python3 there, so only the #! line can
start the script. The fake logs its working directory and arguments and
exits 7, which shows that nix's exit code is the script's own.
"""

import shutil
import subprocess
from dataclasses import dataclass

import pytest

from project_setup.scripts import script_path

FAKE_NIX = """#!/bin/sh
{
  echo "cwd=$(pwd -P)"
  for a in "$@"; do echo "arg=$a"; done
} >"$NIX_LOG"
exit 7
"""


@dataclass(frozen=True)
class Run:
    exit_code: int
    nix_log: tuple


@pytest.mark.parametrize("name", ["context", "decisions"])
def test_with_no_python3_on_path_a_script_starts_through_nix_develop(tmp_path, name):
    script = tmp_path / "repo" / "script" / name
    script.parent.mkdir(parents=True)
    shutil.copy2(script_path(name), script)
    docs = (tmp_path / "repo" / "docs").resolve()
    docs.mkdir()
    bin_dir = tmp_path / "bin"
    bin_dir.mkdir()
    (bin_dir / "nix").write_text(FAKE_NIX)
    (bin_dir / "nix").chmod(0o755)
    log = tmp_path / "nix.log"
    log.touch()

    done = subprocess.run(
        [str(script), "rb-1", "x y"],
        cwd=docs,
        env={"PATH": str(bin_dir), "NIX_LOG": str(log)},
        capture_output=True,
        text=True,
        check=False,
    )

    got = Run(done.returncode, tuple(log.read_text().splitlines()))
    want = Run(
        exit_code=7,
        nix_log=(
            f"cwd={docs}",
            "arg=develop",
            "arg=--no-warn-dirty",
            "arg=-c",
            "arg=python3",
            f"arg={script}",
            "arg=rb-1",
            "arg=x y",
        ),
    )
    assert got == want, done.stderr
