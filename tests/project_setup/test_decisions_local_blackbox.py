"""Black-box test of script/decisions importing a repo's script/local/decisions.py.

The file holds one test by design: the real entry point loading the
module, writing the index where DECISIONS_OUT says, and calling
decisions_after last. It has no separate default-state test because the
default (no local module) is already proved by test_decisions_blackbox.py.
The hook rows, the refusals that skip the hook, and the comment-only module
run in-process in test_decisions_local_inprocess.py; the rules beneath
them are unit-tested in test_decisions_local_unit.py.
"""

import shutil
import subprocess
from dataclasses import dataclass, replace

import pytest

from project_setup import a
from project_setup.scripts import env_with_first_on_path, script_path

pytestmark = pytest.mark.slow


@dataclass(frozen=True)
class Run:
    exit_code: int
    stdout: str
    docs: tuple  # every file under docs/, relative to it
    index_title: object  # first line of the file at the output path, None when absent


def run(overrides=None):
    default = Run(
        exit_code=0,
        stdout="wrote docs/decisions.md\n",
        docs=("decisions.md",),
        index_title="# Decisions",
    )
    return replace(default, **(overrides or {}))


def run_script(repo, fake_bin, out="docs/decisions.md"):
    shutil.copy(script_path("decisions"), repo / "script" / "decisions")
    (repo / "script" / "decisions").chmod(0o755)

    done = subprocess.run(
        ["script/decisions"],
        cwd=repo,
        env=env_with_first_on_path(fake_bin),
        capture_output=True,
        text=True,
        check=False,
    )

    index = repo / out
    return Run(
        exit_code=done.returncode,
        stdout=done.stdout,
        docs=tuple(
            sorted(
                str(p.relative_to(repo / "docs"))
                for p in (repo / "docs").rglob("*")
                if p.is_file()
            )
        ),
        index_title=index.read_text().splitlines()[0] if index.exists() else None,
    )


def test_a_local_module_moves_the_index_and_its_hook_runs_after_the_write(
    repo, fake_bin
):
    a.local_decisions().with_out("docs/adr/decisions.md").with_hook_printing(
        "'rendered', path"
    ).write(repo)

    got = run_script(repo, fake_bin, out="docs/adr/decisions.md")

    assert got == run(
        {
            "stdout": "wrote docs/adr/decisions.md\nrendered docs/adr/decisions.md\n",
            "docs": ("adr/decisions.md",),
        }
    )
