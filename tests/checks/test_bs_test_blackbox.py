"""bs-test, black-box: a project runs script/test with bjornstack's package.

A temporary project takes this checkout as its flake input, with its nixpkgs
following bjornstack's so nothing else is downloaded, and runs the real nix,
git, go and gotestsum through the shared entry point. Its pytest suite runs
the interpreter these tests run with.
"""

import os
import re
import subprocess
import sys
from dataclasses import dataclass
from pathlib import Path

import pytest

from checks.repos import git, write

REPO = Path(__file__).resolve().parents[2]

PROJECT_FLAKE = """{
  inputs.bjornstack.url = "git+file://@REPO@";
  inputs.nixpkgs.follows = "bjornstack/nixpkgs";

  outputs = { self, nixpkgs, bjornstack }: {
    devShells = nixpkgs.lib.genAttrs [ "x86_64-linux" "aarch64-darwin" ] (system:
      let pkgs = nixpkgs.legacyPackages.${system};
      in {
        default = pkgs.mkShell {
          packages = [
            bjornstack.packages.${system}.default pkgs.go_1_27 pkgs.gotestsum
          ];
        };
      });
  };
}
"""

# The whole of a project's script/test, as the README shows it.
ENTRY_POINT = """#!/usr/bin/env -S nix develop --no-warn-dirty -c sh
cd "$(dirname "$0")/.." && exec bs-test "$@"
"""

SUITE_FLAGS = """#!/usr/bin/env sh
for flag; do
  case $flag in --reports=*) reports=${flag#--reports=} ;; esac
done
"""

GO_TEST_SUITE = (
    SUITE_FLAGS + 'exec gotestsum --junitfile "$reports/go.xml" -- ./...\n'
)

PYTEST_SUITE = SUITE_FLAGS + (
    f"exec '{sys.executable}' -m pytest -p no:cacheprovider"
    ' --junitxml="$reports/pytest.xml" tests\n'
)


# A pytest suite that breaks before it starts pytest, so writes no report.
BROKEN_SUITE = SUITE_FLAGS + "echo cannot start\nexit 3\n"


def executable(name, text):
    write(name, text)
    Path(name).chmod(0o755)


def new_project(pytest_suite=PYTEST_SUITE):
    """Commit, in the current repository, a project with a failing pytest.

    go-test passes and pytest_suite is the text of the suite named pytest.
    """
    write("flake.nix", PROJECT_FLAKE.replace("@REPO@", str(REPO)))
    executable("script/fmt", "#!/usr/bin/env sh\nexit 0\n")
    executable("script/test", ENTRY_POINT)
    executable("script/test.d/go-test", GO_TEST_SUITE)
    executable("script/test.d/pytest", pytest_suite)
    write("go.mod", "module example.com/shop\n\ngo 1.27\n")
    write(
        "order/order_test.go",
        'package order\n\nimport "testing"\n\n'
        "func TestTotal(t *testing.T) {}\n",
    )
    write("tests/test_total.py", "def test_total():\n    assert 41 == 42\n")
    git("add", "-A")
    git("commit", "-q", "-m", "Set up the project")


@dataclass(frozen=True)
class Outcome:
    exit_code: int
    suite_lines: list[str]
    last_line: str
    names_the_test: bool
    shows_the_error: bool
    shows_cannot_start: bool
    logs: int


def run_script_test(project):
    """Run the project's script/test without CI, times and LOG replaced."""
    env = {
        name: value
        for name, value in os.environ.items()
        if name not in ("CI", "PYTEST_ADDOPTS")
    } | {"GOTOOLCHAIN": "local"}
    done = subprocess.run(
        [str(project / "script" / "test")],
        cwd=project,
        env=env,
        capture_output=True,
        text=True,
        check=False,
    )
    stdout = re.sub(r"\(\d+\.\d s\)", "(T s)", done.stdout)
    logs = list(project.glob("tmp/test/*.log"))
    for log in logs:
        stdout = stdout.replace(str(log.relative_to(project)), "LOG")
    lines = stdout.splitlines()
    outcome = Outcome(
        exit_code=done.returncode,
        suite_lines=[
            line for line in lines if line.startswith(("go-test:", "pytest:"))
        ],
        last_line=lines[-1] if lines else "",
        names_the_test=any(
            line.startswith("  ") and "test_total" in line for line in lines
        ),
        shows_the_error=any(
            line.startswith("    ") and "assert 41 == 42" in line
            for line in lines
        ),
        # Indented, under the line of pytest, which runs last.
        shows_cannot_start="    cannot start"
        in "\n".join(lines).partition("\npytest:")[2].splitlines(),
        logs=len(logs),
    )
    return outcome, done.stdout + done.stderr


def test_the_readme_shows_the_entry_point_of_script_test():
    assert ENTRY_POINT in (REPO / "README.md").read_text()


@pytest.mark.parametrize(
    "fact",
    [
        "--reports=",
        "--keep-going",
        "gotestsum",
        "go vet",
        "PLAYWRIGHT_JUNIT_INCLUDE_RETRIES",
    ],
    ids=[
        "the README names the flag for the reports folder",
        "the README names the flag for running every step",
        "the README says a Go suite needs gotestsum",
        "the README says a Go suite runs go vet",
        "the README names what a Playwright suite sets",
    ],
)
def test_the_readme_says_what_a_suite_is_told_and_needs(fact):
    assert fact in (REPO / "README.md").read_text()


@pytest.mark.slow
def test_a_failing_test_is_named_with_its_error(repo):
    new_project()

    got, printed = run_script_test(repo)

    assert got == Outcome(
        exit_code=1,
        suite_lines=[
            "go-test: ok (T s)",
            "pytest: FAILED (T s), 1 of 1 tests failed",
        ],
        last_line="script/test: failed: pytest; full output in LOG",
        names_the_test=True,
        shows_the_error=True,
        shows_cannot_start=False,
        logs=1,
    ), printed


@pytest.mark.slow
def test_a_suite_that_breaks_before_its_report_still_fails(repo):
    new_project(pytest_suite=BROKEN_SUITE)

    got, printed = run_script_test(repo)

    assert got == Outcome(
        exit_code=1,
        suite_lines=[
            "go-test: ok (T s)",
            "pytest: FAILED (T s), no report; last lines:",
        ],
        last_line="script/test: failed: pytest; full output in LOG",
        names_the_test=False,
        shows_the_error=False,
        shows_cannot_start=True,
        logs=1,
    ), printed
