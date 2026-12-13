"""evals/protocols/check.sh: grading one reader answer against a key.

The script is glue over a key file, go.md's rule ids and an answer file,
so each case runs it as a process on a copy laid out like the repo: a
key with one required go.md id, one required strategy id and one
allowed go.md id, and a go.md holding those rules. The cases cover how
a bare id is read; the rest of the grading is what the first runs used.
"""

import shutil
import subprocess
from pathlib import Path

import pytest

SCRIPT = Path(__file__).resolve().parents[2] / "evals" / "protocols" / "check.sh"

KEY = """\
# Key

## Required

- `go.md test-pkg`: a reason.
- `testing#adds-something-new`: a reason.

## Allowed

- `go.md test-helper`: a reason.

## Not in the key

`go.md test-ctx`.
"""

GO_MD = "".join(
    f"**{rule}.** A rule.\n\n" for rule in ("test-pkg", "test-helper", "test-ctx")
)


@pytest.fixture
def repo(tmp_path):
    protocols = tmp_path / "evals" / "protocols"
    (protocols / "go-x").mkdir(parents=True)
    shutil.copy(SCRIPT, protocols / "check.sh")
    (protocols / "go-x" / "key.md").write_text(KEY)
    (tmp_path / "languages").mkdir()
    (tmp_path / "languages" / "go.md").write_text(GO_MD)
    return tmp_path


def grade(repo, answer):
    path = repo / "answer.txt"
    path.write_text(answer)
    result = subprocess.run(
        ["bash", str(repo / "evals" / "protocols" / "check.sh"), "go-x", str(path)],
        capture_output=True,
        text=True,
    )
    return result.returncode, result.stdout.splitlines()


@pytest.mark.parametrize(
    "answer, want",
    [
        pytest.param(
            "go.md test-pkg\ntesting#adds-something-new\n",
            (
                0,
                [
                    "cited: go.md test-pkg testing#adds-something-new",
                    "missed: ",
                    "outside: ",
                    "PASS",
                ],
            ),
            id="full citations pass",
        ),
        pytest.param(
            "test-pkg\ntesting#adds-something-new\ntest-helper\n",
            (
                0,
                [
                    "cited: go.md test-helper go.md test-pkg testing#adds-something-new",
                    "missed: ",
                    "outside: ",
                    "PASS",
                ],
            ),
            id="bare go.md ids count as their citations",
        ),
        pytest.param(
            "adds-something-new\n",
            (
                1,
                [
                    "cited: adds-something-new",
                    "missed: go.md test-pkg testing#adds-something-new",
                    "outside: adds-something-new",
                    "FAIL",
                ],
            ),
            id="a bare strategy id stays outside the key",
        ),
        pytest.param(
            "go.md test-pkg\ntesting#adds-something-new\ntest-ctx\nfoo#bar\n",
            (
                1,
                [
                    "cited: foo#bar go.md test-ctx go.md test-pkg testing#adds-something-new",
                    "missed: ",
                    "outside: foo#bar go.md test-ctx",
                    "FAIL",
                ],
            ),
            id="a bare go.md id outside the key fails as its citation",
        ),
    ],
)
def test_check(repo, answer, want):
    got = grade(repo, answer)

    assert got == want, "expected the exit code and the cited, missed, outside and verdict lines"
