"""bs-fmt, black-box: a project gets the command from bjornstack's flake.

A temporary project takes this checkout as its flake input, with its nixpkgs
following bjornstack's so nothing else is downloaded, and runs the real nix.
The checkout stands in for the locked commit A: nix locks what it holds now,
and names a checkout with uncommitted changes to tracked files <hash>-dirty.
"""

import subprocess
from dataclasses import dataclass
from pathlib import Path

import pytest

REPO = Path(__file__).resolve().parents[2]

PROJECT_FLAKE = """{
  inputs.bjornstack.url = "git+file://@REPO@";
  inputs.nixpkgs.follows = "bjornstack/nixpkgs";

  outputs = { self, nixpkgs, bjornstack }: {
    devShells = nixpkgs.lib.genAttrs [ "x86_64-linux" "aarch64-darwin" ] (system: {
      default = nixpkgs.legacyPackages.${system}.mkShell {
        packages = [ bjornstack.packages.${system}.default ];
      };
    });
  };
}
"""


@dataclass(frozen=True)
class Outcome:
    exit_code: int
    stdout: str


def git_stdout(*args):
    return subprocess.run(
        ["git", "-C", str(REPO), *args], capture_output=True, text=True, check=True
    ).stdout.strip()


def checkout_revision():
    """What nix calls this checkout's commit; untracked files do not dirty it."""
    head = git_stdout("rev-parse", "HEAD")
    changed = git_stdout("status", "--porcelain", "--untracked-files=no")
    return f"{head}-dirty" if changed else head


@pytest.mark.slow
def test_the_projects_shell_has_the_command_at_the_locked_commit(tmp_path):
    (tmp_path / "flake.nix").write_text(PROJECT_FLAKE.replace("@REPO@", str(REPO)))
    want = Outcome(exit_code=0, stdout=f"bs-fmt {checkout_revision()}\n")

    done = subprocess.run(
        ["nix", "develop", "-c", "bs-fmt", "--version"],
        cwd=tmp_path,
        capture_output=True,
        text=True,
        check=False,
    )

    got = Outcome(exit_code=done.returncode, stdout=done.stdout)
    assert got == want, done.stderr
