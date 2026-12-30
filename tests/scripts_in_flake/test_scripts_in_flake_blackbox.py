"""script/*, black-box: each dev script puts itself in the flake's dev shell.

Two tests, one per boundary, as the story's two scenarios. The outline
(bump, check-ids, context, decisions, protocol-coverage, source-drift, test;
FLAKE_DEV_SHELL unset or bjornstack) is one parametrised test over the real scripts, run by
path as executables from the repo's script/ directory with a fake nix as the
only tool on PATH: no python3, so only the shebang can reach the flake's
shell. The fake nix logs its arguments, working directory and stdin, and
exits 7. The unhappy case runs the real nix from outside the repo, on a
scratch copy of bump and the manifests, so a script that runs anyway cannot
touch the repo's own manifests. The copy has flake.nix and flake.lock beside
it so that a shebang that looked for the flake by the script's own location
would succeed, run bump and change the manifests; nix looks from the
working directory, finds none and fails. The file is small because it
checks only the shebang: bump and protocol-coverage have their own tests,
which run copies as python3 <copy>, and check-ids, context and decisions
have none under tests/.
"""

import os
import shutil
import subprocess
from dataclasses import dataclass
from pathlib import Path

import pytest

REPO = Path(__file__).resolve().parents[2]
PLUGIN = "plugin/.claude-plugin/plugin.json"
MARKETPLACE = ".claude-plugin/marketplace.json"
NO_FLAKE = "could not find a flake.nix file"

FAKE_NIX = """#!/bin/sh
{
  for a in "$@"; do echo "arg=$a"; done
  echo "cwd=$(pwd -P)"
  echo "stdin=$(cat)"
} >> "$NIX_LOG"
exit 7
"""


@dataclass(frozen=True)
class Outcome:
    exit_code: int
    nix_log: tuple


@dataclass(frozen=True)
class Refusal:
    exit_code: int
    nix_found_no_flake: bool
    plugin: str
    marketplace: str


def clean_env():
    return {
        k: v
        for k, v in os.environ.items()
        if k != "FLAKE_DEV_SHELL" and not k.startswith("GIT_")
    }


def fake_nix_path(tmp_path):
    """A PATH holding the fake nix and cat, and no python3."""
    bin_dir = tmp_path / "bin"
    bin_dir.mkdir()
    nix = bin_dir / "nix"
    nix.write_text(FAKE_NIX)
    nix.chmod(0o755)
    (bin_dir / "cat").symlink_to(shutil.which("cat"))
    return str(bin_dir)


@pytest.mark.parametrize(
    ("script", "marker", "interpreter"),
    [
        pytest.param("bump", None, "python3", id="bump, outside the shell"),
        pytest.param("context", None, "python3", id="context, outside the shell"),
        pytest.param("decisions", None, "python3", id="decisions, outside the shell"),
        pytest.param("check-ids", None, "python3", id="check-ids, outside the shell"),
        pytest.param(
            "protocol-coverage", None, "python3", id="protocol-coverage, outside the shell"
        ),
        pytest.param("source-drift", None, "sh", id="source-drift, outside the shell"),
        pytest.param("test", None, "sh", id="test, outside the shell"),
        pytest.param("bump", "bjornstack", "python3", id="bump, inside the shell"),
        pytest.param("test", "bjornstack", "sh", id="test, inside the shell"),
    ],
)
def test_a_script_started_in_the_repo_runs_in_the_flakes_shell(
    tmp_path, script, marker, interpreter
):
    log = tmp_path / "nix.log"
    script_dir = (REPO / "script").resolve()
    path = str(script_dir / script)
    env = {
        **clean_env(),
        "PATH": fake_nix_path(tmp_path),
        "NIX_LOG": str(log),
        **({"FLAKE_DEV_SHELL": marker} if marker else {}),
    }

    done = subprocess.run(
        [path, "x y", "z"],
        cwd=script_dir,
        env=env,
        input="in",
        capture_output=True,
        text=True,
        check=False,
    )

    want = Outcome(
        exit_code=7,
        nix_log=(
            "arg=develop",
            "arg=--no-warn-dirty",
            "arg=-c",
            f"arg={interpreter}",
            f"arg={path}",
            "arg=x y",
            "arg=z",
            f"cwd={script_dir}",
            "stdin=in",
        ),
    )
    got = Outcome(
        exit_code=done.returncode,
        nix_log=tuple(log.read_text().splitlines()) if log.exists() else (),
    )
    assert got == want, done.stderr


def test_a_script_started_outside_the_repo_fails_and_changes_nothing(tmp_path):
    root = tmp_path / "repo"
    (root / "script").mkdir(parents=True)
    shutil.copy2(REPO / "script" / "bump", root / "script" / "bump")
    for rel in (PLUGIN, MARKETPLACE, "flake.nix", "flake.lock"):
        (root / rel).parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(REPO / rel, root / rel)
    elsewhere = tmp_path / "elsewhere"
    elsewhere.mkdir()
    want = Refusal(
        exit_code=1,
        nix_found_no_flake=True,
        plugin=(REPO / PLUGIN).read_text(),
        marketplace=(REPO / MARKETPLACE).read_text(),
    )

    done = subprocess.run(
        [str(root / "script" / "bump"), "patch"],
        cwd=elsewhere,
        env=clean_env(),
        capture_output=True,
        text=True,
        check=False,
    )

    got = Refusal(
        exit_code=done.returncode,
        nix_found_no_flake=NO_FLAKE in done.stderr,
        plugin=(root / PLUGIN).read_text(),
        marketplace=(root / MARKETPLACE).read_text(),
    )
    assert got == want, done.stderr
