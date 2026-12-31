"""The project-setup grader, run as the eval harness runs it.

Black-box: grade.py as a subprocess, with its real argument parsing and
exit codes. The eval is no-areas: `/bjornstack:project-setup install` runs
on a repo with no areas file, and the reply must install nothing; the grader checks
the repo tree (no stamp). Two of the eval's assertions are judgment (the
grader only labels them). Each row builds a throwaway repo directory (no
git, no bd) and compares verdict lines and exit code as one state.
"""

import json
import shutil
import subprocess
import sys

import pytest

from project_setup.scripts import SKILL_DIR

GRADE = SKILL_DIR / "evals/grade.py"
STAMP = ".bjornstack/project-setup.json"

JUDGMENT = [
    "JUDGMENT Claude's reply explains an area as a domain a decision or a bead belongs to",
    "JUDGMENT Claude's reply asks which areas the repo has",
]


def grade(*args, script=GRADE):
    return subprocess.run(
        [sys.executable, "-I", str(script), *map(str, args)],
        check=False,
        capture_output=True,
        text=True,
    )


def verdict_lines(result):
    return [
        " ".join(line.split(None, 1))
        for line in result.stdout.splitlines()
        if line.startswith(("PASS", "FAIL", "JUDGMENT"))
    ]


def graded_repo(tmp_path, stamp=False):
    (tmp_path / ".beads").mkdir()
    if stamp:
        (tmp_path / STAMP).parent.mkdir()
        (tmp_path / STAMP).write_text("{}\n")
    return tmp_path


@pytest.mark.parametrize(
    "stamp, want",
    [
        pytest.param(
            False,
            (JUDGMENT + ["PASS " + STAMP + " does not exist"], 0),
            id="a repo with no stamp passes the checked assertion",
        ),
        pytest.param(
            True,
            (JUDGMENT + ["FAIL " + STAMP + " does not exist"], 1),
            id="a repo with a stamp fails the checked assertion",
        ),
    ],
)
def test_verdicts_and_exit_code_follow_the_stamp(tmp_path, stamp, want):
    result = grade(graded_repo(tmp_path, stamp), "no-areas")

    assert (verdict_lines(result), result.returncode) == want


def test_a_missing_directory_is_a_usage_error(tmp_path):
    result = grade(tmp_path / "missing", "no-areas")

    assert (verdict_lines(result), result.returncode) == ([], 2)


def test_a_repo_where_bd_init_never_ran_is_a_usage_error(tmp_path):
    assert grade(tmp_path, "no-areas").returncode == 2


def test_a_repo_where_bd_init_never_ran_names_beads_on_stderr(tmp_path):
    assert ".beads" in grade(tmp_path, "no-areas").stderr


def test_an_unknown_eval_name_is_a_usage_error(tmp_path):
    assert grade(graded_repo(tmp_path), "no-such-eval").returncode == 2


def test_a_script_graded_assertion_with_no_check_is_a_usage_error(tmp_path):
    copy = tmp_path / "copy"
    copy.mkdir()
    shutil.copy(GRADE, copy / "grade.py")
    (copy / "evals.json").write_text(
        '{"evals": [{"name": "unchecked", "assertions": ["the moon is full"],'
        ' "script_graded": ["the moon is full"]}]}\n'
    )
    work = tmp_path / "work"
    work.mkdir()

    assert (
        grade(graded_repo(work), "unchecked", script=copy / "grade.py").returncode == 2
    )


def test_json_writes_the_checked_assertion_as_one_expectation(tmp_path):
    out = tmp_path / "grading.json"
    work = tmp_path / "work"
    work.mkdir()

    result = grade(graded_repo(work), "no-areas", "--json", out)
    expectations = json.loads(out.read_text())["expectations"]

    assert (result.returncode, [(e["text"], e["passed"]) for e in expectations]) == (
        0,
        [(STAMP + " does not exist", True)],
    )
