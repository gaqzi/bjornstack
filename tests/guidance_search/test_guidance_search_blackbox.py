"""plugin/script/guidance-search, black-box: the real script and texts.

One happy and one unhappy run, each from a directory outside the repo. The
file is small because every other rule is proven on `main` in
test_guidance_search_unit.py.
"""

import subprocess
from dataclasses import dataclass
from pathlib import Path

import pytest

pytestmark = pytest.mark.slow

SCRIPT = Path(__file__).resolve().parents[2] / "plugin" / "script" / "guidance-search"


@dataclass(frozen=True)
class Outcome:
    exit_code: int
    stdout: str
    stderr: str


def guidance_search(cwd, *args):
    return subprocess.run(
        [str(SCRIPT), *args], cwd=cwd, capture_output=True, text=True, check=False
    )


def test_a_question_in_plain_words_prints_passages_under_their_sources(tmp_path):
    done = guidance_search(tmp_path, "a file my code reads is missing")

    headings = [
        line for line in done.stdout.splitlines() if line and not line.startswith(" ")
    ]
    assert (done.returncode, done.stderr) == (0, "")
    assert 1 <= len(headings) <= 5, done.stdout
    assert {h.split("/")[0] for h in headings} <= {"strategies", "tenets"}, headings


def test_showing_a_source_that_is_not_there_fails(tmp_path):
    done = guidance_search(tmp_path, "--show", "strategies/no-such")

    got = Outcome(done.returncode, done.stdout, done.stderr)
    assert got == Outcome(
        exit_code=2,
        stdout="",
        stderr="no strategies/no-such; use a source as a search prints it\n",
    )
