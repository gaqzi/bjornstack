"""The flake guard of the formatter scripts of older releases, black-box.

The guard is a few lines of glue at the top of the newest formatter release's
script/fmt and script/fmt.d/markdown that re-runs the script through nix
develop unless FLAKE_DEV_SHELL equals the value the project's flake.nix sets.
It is tested here as the shell sees it: the two scripts, copied into a
temporary project, run as a process with a fake nix as the only tool on PATH
(as tests/test_flake_guard_blackbox.py does for this repo's own scripts). The
fake logs its working directory and arguments, one line per call, and
exits 0; one test swaps in a fake that enters a shell without
FLAKE_DEV_SHELL, as a flake whose marker is off the default dev shell does.
Each test compares one whole Run. The marker's definition has a
table of its own because it is a rule, not a scenario.
"""

import os
import shutil
import subprocess
from dataclasses import dataclass, replace

import pytest

from project_setup.scripts import formatter_release_dir

FMT = "script/fmt"
MARKDOWN = "script/fmt.d/markdown"
MARKER = 'FLAKE_DEV_SHELL = "demo";\n'
FLAKE = f"{{ devShells.default = mkShell {{ shellHook = ''\n  {MARKER}''; }}; }}\n"
FILE_TYPES = "md markdown MD\n"


@dataclass(frozen=True)
class Run:
    code: int = 0
    stdout: str = ""
    stderr: str = ""
    calls: tuple = ()


def run(**overrides):
    return replace(Run(), **overrides)


def no_marker(script):
    return (
        f"{script}: flake.nix sets no single FLAKE_DEV_SHELL; add a line"
        ' FLAKE_DEV_SHELL = "<name>"; to its dev shell\n'
    )


def no_nix(script):
    return (
        f"{script}: nix not found; install it from https://nixos.org/download"
        " and enable flakes\n"
    )


def loop_message(script):
    return (
        f'{script}: nix develop entered a shell whose FLAKE_DEV_SHELL is not "demo";'
        ' add the line FLAKE_DEV_SHELL = "demo"; to the flake\'s default dev shell\n'
    )


def launch(
    tmp_path,
    script,
    args=(),
    *,
    flake=FLAKE,
    shell=None,
    nix_installed=True,
    cwd="",
    enters_unmarked_shell=False,
):
    """Run a release's copy of `script` in a temp project; PATH holds only the fake nix and dirname."""
    root = (tmp_path / "repo").resolve()
    for name in (FMT, MARKDOWN):
        (root / name).parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(formatter_release_dir() / "files" / name, root / name)
    (root / "docs").mkdir(exist_ok=True)
    if flake is not None:
        (root / "flake.nix").write_text(flake)
    bin_dir = tmp_path / "bin"
    bin_dir.mkdir()
    os.symlink(shutil.which("dirname"), bin_dir / "dirname")
    log = tmp_path / "calls"
    log.touch()
    if nix_installed:
        nix = bin_dir / "nix"
        nix.write_text(
            "#!/bin/sh\n"
            f'printf "%s" "$(pwd -P)" >>"{log}"\n'
            f'for a in "$@"; do printf " %s" "$a" >>"{log}"; done\n'
            f'echo >>"{log}"\n'
        )
        if enters_unmarked_shell:
            # runs the command after -c in the same environment, FLAKE_DEV_SHELL still unset;
            # a fourth call is a loop, cut short so a missing guard fails instead of hanging
            nix.write_text(
                nix.read_text()
                + f'[ "$(wc -l <"{log}")" -le 3 ] || exit 99\n'
                + 'while [ "$1" != -c ]; do shift; done\nshift\nexec "$@"\n'
            )
            os.symlink(shutil.which("env"), bin_dir / "env")
            os.symlink(shutil.which("python3"), bin_dir / "python3")
            os.symlink(shutil.which("wc"), bin_dir / "wc")
        nix.chmod(0o755)
    env = {"PATH": str(bin_dir)}
    if shell is not None:
        env["FLAKE_DEV_SHELL"] = shell
    done = subprocess.run(
        ["/bin/sh", str(root / script), *args],
        cwd=root / cwd,
        env=env,
        capture_output=True,
        text=True,
        check=False,
        timeout=20,
    )

    def named(text):
        return text.replace(str(root), "<root>")

    calls = tuple(named(line) for line in log.read_text().splitlines())
    return Run(done.returncode, done.stdout, named(done.stderr), calls)


@pytest.mark.parametrize(
    ("script", "shell", "cwd", "args", "want"),
    [
        pytest.param(
            FMT,
            None,
            "docs",
            ["--all"],
            "<root> develop -c script/fmt --all",
            id="fmt with the shell unset runs from the root",
        ),
        pytest.param(
            MARKDOWN,
            None,
            "",
            ["file-types"],
            "<root> develop <root> -c <root>/script/fmt.d/markdown file-types",
            id="markdown with the shell unset",
        ),
    ],
)
def test_outside_the_shell_a_script_reruns_through_nix_develop(
    tmp_path, script, shell, cwd, args, want
):
    got = launch(tmp_path, script, args, shell=shell, cwd=cwd)

    assert got == run(calls=(want,))


@pytest.mark.parametrize(
    ("script", "args", "want"),
    [
        pytest.param(FMT, ["--bogus"], run(code=2), id="fmt"),
        pytest.param(MARKDOWN, ["file-types"], run(stdout=FILE_TYPES), id="markdown"),
    ],
)
def test_inside_the_shell_a_script_runs_directly_without_nix(
    tmp_path, script, args, want
):
    got = launch(tmp_path, script, args, shell="demo", nix_installed=False)

    assert (got.code, got.stdout, got.calls) == (want.code, want.stdout, ())


def test_a_project_with_no_flake_nix_runs_the_script_as_before(tmp_path):
    got = launch(tmp_path, MARKDOWN, ["file-types"], flake=None, nix_installed=False)

    assert got == run(stdout=FILE_TYPES)


@pytest.mark.parametrize(
    ("script", "flake"),
    [
        pytest.param(MARKDOWN, "{ }\n", id="no line naming FLAKE_DEV_SHELL"),
        pytest.param(
            FMT,
            'FLAKE_DEV_SHELL = "demo";\nFLAKE_DEV_SHELL = "x";\n',
            id="two lines with different values",
        ),
        pytest.param(FMT, '# FLAKE_DEV_SHELL = "demo";\n', id="only a comment line"),
    ],
)
def test_a_flake_nix_with_no_single_marker_is_refused_before_anything_runs(
    tmp_path, script, flake
):
    got = launch(tmp_path, script, flake=flake)

    assert got == run(code=1, stderr=no_marker(script))


@pytest.mark.parametrize("script", [FMT, MARKDOWN])
def test_outside_the_shell_without_nix_a_script_refuses_before_anything_runs(
    tmp_path, script
):
    got = launch(tmp_path, script, nix_installed=False)

    assert got == run(code=1, stderr=no_nix(script))


@pytest.mark.parametrize(
    ("flake", "want"),
    [
        pytest.param(
            '\t  FLAKE_DEV_SHELL = "demo"; # keep\n',
            run(stdout=FILE_TYPES),
            id="leading spaces and tabs and trailing text are allowed",
        ),
        pytest.param(
            'FLAKE_DEV_SHELL = "demo";\nFLAKE_DEV_SHELL = "demo";\n',
            run(stdout=FILE_TYPES),
            id="two lines with the same value are one value",
        ),
        pytest.param(
            'FLAKE_DEV_SHELL = "";\n',
            run(code=1, stderr=no_marker(MARKDOWN)),
            id="an empty name is no marker",
        ),
        pytest.param(
            'x FLAKE_DEV_SHELL = "demo";\n',
            run(code=1, stderr=no_marker(MARKDOWN)),
            id="text before the name is no marker",
        ),
        pytest.param(
            'FLAKE_DEV_SHELL = "demo"\n',
            run(code=1, stderr=no_marker(MARKDOWN)),
            id="a line without its semicolon is no marker",
        ),
    ],
)
def test_the_marker_line_is_read_as_defined(tmp_path, flake, want):
    got = launch(tmp_path, MARKDOWN, ["file-types"], flake=flake, shell="demo")

    assert got == want


@pytest.mark.parametrize(
    ("script", "args", "want_call"),
    [
        pytest.param(
            FMT, ["--bogus"], "<root> develop -c script/fmt --bogus", id="fmt"
        ),
        pytest.param(
            MARKDOWN,
            ["file-types"],
            "<root> develop <root> -c <root>/script/fmt.d/markdown file-types",
            id="markdown",
        ),
    ],
)
def test_a_dev_shell_without_the_marker_is_refused_on_the_second_entry(
    tmp_path, script, args, want_call
):
    got = launch(tmp_path, script, args, enters_unmarked_shell=True)

    assert got == run(code=1, stderr=loop_message(script), calls=(want_call,))
