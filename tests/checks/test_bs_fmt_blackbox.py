"""bs-fmt, black-box: a project runs script/fmt with bjornstack's package.

A temporary project takes this checkout as its flake input, with its nixpkgs
following bjornstack's so nothing else is downloaded, and runs the real nix,
git and mdformat through the shared entry point.
"""

import os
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

# The whole of a project's script/fmt, as the README shows it.
ENTRY_POINT = """#!/usr/bin/env -S nix develop --no-warn-dirty -c sh
cd "$(dirname "$0")/.." && exec bs-fmt "$@"
"""

# The line in the managed block is 90 characters and stays as it is. The prose
# line is 81. The block uses a link whose definition is outside it, which the
# formatter moves to the end. The rest needs both mdformat plugins (front
# matter, table) and --number (the list).
BADLY_WRAPPED = """---
title: Notes
---

# Notes

<!-- tool:notes -->
This line is written by [other tool], which keeps it, so the formatter leaves it unwrapped
<!-- /tool:notes -->
[other tool]: https://example.com/tool

Every project used to keep a copy of the formatter; bjornstack now ships it here.

|Name|Meaning|
|-|-|
|fmt|rewrite|

1. build
1. check
1. commit
"""

WRAPPED = """---
title: Notes
---

# Notes

<!-- tool:notes -->
This line is written by [other tool], which keeps it, so the formatter leaves it unwrapped
<!-- /tool:notes -->

Every project used to keep a copy of the formatter; bjornstack now ships
it here.

| Name | Meaning |
| ---- | ------- |
| fmt  | rewrite |

1. build
2. check
3. commit

[other tool]: https://example.com/tool
"""


@dataclass(frozen=True)
class Outcome:
    exit_code: int
    errors: list[str]
    a_md: str


def git(project, *args):
    subprocess.run(
        [
            "git",
            "-C",
            str(project),
            "-c",
            "user.name=Test",
            "-c",
            "user.email=test@example.com",
            "-c",
            "commit.gpgsign=false",
            *args,
        ],
        capture_output=True,
        check=True,
    )


def new_project(root):
    """A repository on main whose flake and script/fmt are committed."""
    git(root, "init", "--initial-branch=main")
    (root / "flake.nix").write_text(PROJECT_FLAKE.replace("@REPO@", str(REPO)))
    entry_point = root / "script" / "fmt"
    entry_point.parent.mkdir()
    entry_point.write_text(ENTRY_POINT)
    entry_point.chmod(0o755)
    git(root, "add", "flake.nix", "script/fmt")
    git(root, "commit", "-m", "Set up the project")
    return root


def environment_without_ci():
    return {name: value for name, value in os.environ.items() if name != "CI"}


def run_fmt(project, env):
    done = subprocess.run(
        [str(project / "script" / "fmt")],
        cwd=project,
        env=env,
        capture_output=True,
        text=True,
        check=False,
    )
    outcome = Outcome(
        exit_code=done.returncode,
        errors=[
            line for line in done.stderr.splitlines() if line.startswith("Error: ")
        ],
        a_md=(project / "a.md").read_text(),
    )
    return outcome, done.stderr


def test_the_readme_shows_the_entry_point():
    assert ENTRY_POINT in (REPO / "README.md").read_text()


@pytest.mark.slow
def test_an_uncommitted_badly_wrapped_file_is_rewritten(tmp_path):
    project = new_project(tmp_path)
    (project / "a.md").write_text(BADLY_WRAPPED)

    got, stderr = run_fmt(project, environment_without_ci())

    assert got == Outcome(exit_code=0, errors=[], a_md=WRAPPED), stderr


@pytest.mark.slow
def test_under_ci_a_badly_wrapped_file_is_reported_and_not_touched(tmp_path):
    project = new_project(tmp_path)
    (project / "a.md").write_text(BADLY_WRAPPED)
    git(project, "add", "a.md")
    git(project, "commit", "-m", "Add notes")

    got, stderr = run_fmt(project, environment_without_ci() | {"CI": "true"})

    assert got == Outcome(
        exit_code=1,
        errors=['Error: File "a.md" is not formatted.'],
        a_md=BADLY_WRAPPED,
    ), stderr
