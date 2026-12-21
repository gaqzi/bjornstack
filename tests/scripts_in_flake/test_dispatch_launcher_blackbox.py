"""dispatch and work-status scripts, black-box: each runs bare where python3 is only in the project's flake.

The file is small because the scripts' own behaviour is proven in
tests/dispatch_scripts and tests/work_status; this checks only how they start.

Every script is run by its absolute path from a project directory P, with a
PATH of sh, git and stand-ins only. The stand-in nix records its arguments,
then runs the real python3 by absolute path, from outside that PATH, on what
follows its "python3" argument, as `nix develop P --no-warn-dirty -c python3
<script> <args>` would.
"""

import os
import shutil
import subprocess
import sys
from dataclasses import dataclass
from pathlib import Path

import pytest

pytestmark = pytest.mark.slow

REPO = Path(__file__).resolve().parents[2]
DISPATCH = REPO / "plugin" / "skills" / "dispatch" / "script"
WORK_STATUS = REPO / "plugin" / "skills" / "work-status" / "script"
WRITE_RECORD = WORK_STATUS / "write-record"
TIMEOUT = 60

STAND_IN_NIX = """#!/bin/sh
printf '%s\\n' "$@" >> "$NIX_LOG"
{cat} > "$STDIN_LOG"
while [ "$#" -gt 0 ] && [ "$1" != python3 ]; do shift; done
[ "$#" -gt 0 ] || exit 99
shift
exec {python3} "$@" </dev/null
"""

STAND_IN_PYTHON3 = """#!/bin/sh
printf '%s\\n' "$@" >> "$PY_LOG"
{cat} > "$STDIN_LOG"
exec {python3} "$@" </dev/null
"""


@dataclass(frozen=True)
class Outcome:
    exit_code: int
    nix_args: tuple


@dataclass(frozen=True)
class Refusal:
    exit_code: int
    stdout: str
    stderr: str
    nix_called: bool


@dataclass(frozen=True)
class PythonRun:
    nix_called: bool
    python3_args: tuple


@dataclass(frozen=True)
class Passed:
    stdin: str


def clean_env():
    return {k: v for k, v in os.environ.items() if not k.startswith("GIT_")}


def make_path(tmp_path, nix=False, python3=False):
    """A PATH holding sh, git and, as asked, the stand-in nix and python3."""
    bin_dir = tmp_path / "bin"
    bin_dir.mkdir()
    for tool in ("sh", "git"):
        (bin_dir / tool).symlink_to(shutil.which(tool))
    stand_ins = {"cat": shutil.which("cat"), "python3": sys.executable}
    for name, wanted, body in (
        ("nix", nix, STAND_IN_NIX),
        ("python3", python3, STAND_IN_PYTHON3),
    ):
        if wanted:
            stand_in = bin_dir / name
            stand_in.write_text(body.format(**stand_ins))
            stand_in.chmod(0o755)
    return str(bin_dir)


def make_project(tmp_path, flake=True, git=True):
    project = (tmp_path / "p").resolve()
    project.mkdir()
    if flake:
        (project / "flake.nix").write_text("{ }\n")
    if git:
        subprocess.run(
            ["git", "init", "-q", str(project)],
            env=clean_env(),
            check=True,
            capture_output=True,
        )
    return project


def run(tmp_path, script, args, cwd, path, stdin=""):
    env = {
        **clean_env(),
        "PATH": path,
        "NIX_LOG": str(tmp_path / "nix.log"),
        "PY_LOG": str(tmp_path / "py.log"),
        "STDIN_LOG": str(tmp_path / "stdin.log"),
        # keeps git from finding a repository above the scratch directory
        "GIT_CEILING_DIRECTORIES": str(tmp_path.resolve().parent),
    }
    return subprocess.run(
        [str(script), *args],
        cwd=cwd,
        env=env,
        input=stdin,
        capture_output=True,
        text=True,
        check=False,
        timeout=TIMEOUT,
    )


def logged(tmp_path, name):
    log = tmp_path / name
    return tuple(log.read_text().splitlines()) if log.exists() else ()


@pytest.mark.parametrize(
    ("script", "args"),
    [
        pytest.param(DISPATCH / "cleanup-landed", [], id="cleanup-landed"),
        pytest.param(
            DISPATCH / "rebase-and-exec-per-commit", [], id="rebase-and-exec-per-commit"
        ),
        pytest.param(DISPATCH / "squash-fixups", [], id="squash-fixups"),
        pytest.param(DISPATCH / "fast-forward", [], id="fast-forward"),
        pytest.param(DISPATCH / "save-diff", [], id="save-diff"),
        pytest.param(DISPATCH / "make-ledger", [], id="make-ledger"),
        pytest.param(WORK_STATUS / "write-record", [], id="write-record"),
        pytest.param(
            WORK_STATUS / "list-records", ["--sessions", "/x", "{P}"], id="list-records"
        ),
    ],
)
def test_a_script_run_bare_where_python3_is_only_in_the_flake_runs_under_nix(
    tmp_path, script, args
):
    project = make_project(tmp_path)
    args = [a.format(P=project) for a in args]
    want = Outcome(
        exit_code=2,
        nix_args=(
            "develop",
            str(project),
            "--no-warn-dirty",
            "-c",
            "python3",
            str(script),
            *args,
        ),
    )

    done = run(tmp_path, script, args, project, make_path(tmp_path, nix=True))

    got = Outcome(exit_code=done.returncode, nix_args=logged(tmp_path, "nix.log"))
    assert got == want, done.stderr


def test_python3_on_path_is_used_first_and_nix_is_not_called(tmp_path):
    project = make_project(tmp_path)
    clear_dir = tmp_path / "D"
    args = ["--clear", str(clear_dir), "it's quoted"]
    want = PythonRun(
        nix_called=False,
        python3_args=(str(WRITE_RECORD), "--clear", str(clear_dir), "it's quoted"),
    )

    run(
        tmp_path,
        WRITE_RECORD,
        args,
        project,
        make_path(tmp_path, nix=True, python3=True),
    )

    got = PythonRun(
        nix_called=(tmp_path / "nix.log").exists(),
        python3_args=logged(tmp_path, "py.log"),
    )
    assert got == want


def test_no_python3_and_no_flake_refuses_with_one_line(tmp_path):
    project = make_project(tmp_path, flake=False)
    want = Refusal(
        exit_code=2,
        stdout="",
        stderr=f"python3 not found on PATH and no flake.nix at {project}\n",
        nix_called=False,
    )

    done = run(tmp_path, WRITE_RECORD, [], project, make_path(tmp_path, nix=True))

    got = Refusal(
        exit_code=done.returncode,
        stdout=done.stdout,
        stderr=done.stderr,
        nix_called=(tmp_path / "nix.log").exists(),
    )
    assert got == want


def test_no_python3_and_no_nix_refuses_with_one_line(tmp_path):
    project = make_project(tmp_path)
    want = Refusal(
        exit_code=2,
        stdout="",
        stderr=(
            f"python3 not found on PATH and nix not found to enter "
            f"{project}/flake.nix\n"
        ),
        nix_called=False,
    )

    done = run(tmp_path, WRITE_RECORD, [], project, make_path(tmp_path))

    got = Refusal(
        exit_code=done.returncode,
        stdout=done.stdout,
        stderr=done.stderr,
        nix_called=False,
    )
    assert got == want


def test_p_is_the_git_top_level_when_run_from_a_subdirectory(tmp_path):
    project = make_project(tmp_path)
    sub = project / "a" / "b"
    sub.mkdir(parents=True)
    want = Outcome(
        exit_code=2,
        nix_args=(
            "develop",
            str(project),
            "--no-warn-dirty",
            "-c",
            "python3",
            str(WRITE_RECORD),
        ),
    )

    done = run(tmp_path, WRITE_RECORD, [], sub, make_path(tmp_path, nix=True))

    got = Outcome(exit_code=done.returncode, nix_args=logged(tmp_path, "nix.log"))
    assert got == want, done.stderr


def test_p_is_the_working_directory_outside_a_git_work_tree(tmp_path):
    project = make_project(tmp_path, git=False)
    want = Outcome(
        exit_code=2,
        nix_args=(
            "develop",
            str(project),
            "--no-warn-dirty",
            "-c",
            "python3",
            str(WRITE_RECORD),
        ),
    )

    done = run(tmp_path, WRITE_RECORD, [], project, make_path(tmp_path, nix=True))

    got = Outcome(exit_code=done.returncode, nix_args=logged(tmp_path, "nix.log"))
    assert got == want, done.stderr


@pytest.mark.parametrize(
    "python3", [True, False], ids=["python3 on PATH", "python3 in the flake"]
)
def test_stdin_reaches_the_python_program(tmp_path, python3):
    project = make_project(tmp_path)
    want = Passed(stdin="in\nput")

    run(
        tmp_path,
        WRITE_RECORD,
        [],
        project,
        make_path(tmp_path, nix=True, python3=python3),
        stdin="in\nput",
    )

    got = Passed(stdin="\n".join(logged(tmp_path, "stdin.log")))
    assert got == want


def test_the_exit_code_of_the_script_run_under_nix_is_the_exit_code_of_the_launcher(
    tmp_path,
):
    project = make_project(tmp_path)
    clear_dir = tmp_path / "D"
    want = Outcome(
        exit_code=0,
        nix_args=(
            "develop",
            str(project),
            "--no-warn-dirty",
            "-c",
            "python3",
            str(WRITE_RECORD),
            "--clear",
            str(clear_dir),
            "u",
        ),
    )

    done = run(
        tmp_path,
        WRITE_RECORD,
        ["--clear", str(clear_dir), "u"],
        project,
        make_path(tmp_path, nix=True),
    )

    got = Outcome(exit_code=done.returncode, nix_args=logged(tmp_path, "nix.log"))
    assert got == want, done.stderr


def test_arguments_with_spaces_and_quotes_reach_python_whole_under_nix(tmp_path):
    project = make_project(tmp_path)
    clear_dir = tmp_path / "D"
    want = Outcome(
        exit_code=2,
        nix_args=(
            "develop",
            str(project),
            "--no-warn-dirty",
            "-c",
            "python3",
            str(WRITE_RECORD),
            "--clear",
            str(clear_dir),
            "it's quoted",
        ),
    )

    done = run(
        tmp_path,
        WRITE_RECORD,
        ["--clear", str(clear_dir), "it's quoted"],
        project,
        make_path(tmp_path, nix=True),
    )

    got = Outcome(exit_code=done.returncode, nix_args=logged(tmp_path, "nix.log"))
    assert got == want, done.stderr
