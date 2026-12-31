"""Black-box tests of script/install refusing a stamp whose "migrated" is not a string.

Black-box only, with no unit layer beneath it: the installer is a sh script
with no functions to call, so its one entry point is the command line.
Each case builds a release chain (R1 <- R2, R2 current, R2 carrying a
migration so a refusal after the migration loop would show) and a repo stamped
at R1, rewrites the stamp so "migrated" holds a value of another JSON type,
and runs the installer to R2. What it left is read back as one Refusal: the
exit code, the output line that names "migrated", the paths that changed
anywhere around the repo, and whether the stamp's bytes are the ones the
test wrote. The string cases (a name, a name off the chain) are covered in
test_install_recovery_blackbox.py, so this file holds only the other types.
"""

import json
from dataclasses import dataclass, replace

import pytest

from project_setup import a
from project_setup.installer import API_AND_WEB_AREAS, run_install_on_chain
from project_setup.readback import tree_drift, tree_snapshot

pytestmark = pytest.mark.slow

STAMP = ".beads/workflow-project-setup.json"


@dataclass(frozen=True)
class Refusal:
    exit_code: int
    migrated_lines: tuple
    drift: tuple
    stamp_unchanged: bool


def refusal(**overrides):
    """A run that refused: exit 1, one line naming migrated as a number, nothing changed."""
    return replace(
        Refusal(
            exit_code=1,
            migrated_lines=(
                "refusing: .beads/workflow-project-setup.json migrated has type number, must be a string; nothing was written",
            ),
            drift=(),
            stamp_unchanged=True,
        ),
        **overrides,
    )


def stamped_with(root, value):
    path = root / STAMP
    path.write_text(json.dumps({**json.loads(path.read_text()), "migrated": value}))
    return path.read_bytes()


def observe(root, ran, before, stamp_bytes):
    return Refusal(
        exit_code=ran.exit_code,
        migrated_lines=tuple(
            line for line in ran.output.splitlines() if "migrated" in line
        ),
        drift=tree_drift(before, tree_snapshot(root)),
        stamp_unchanged=(root / STAMP).read_bytes() == stamp_bytes,
    )


NOT_A_STRING = [
    pytest.param(3, "number", id="a number"),
    pytest.param(["R2"], "array", id="a list"),
    pytest.param({"name": "R2"}, "object", id="an object"),
    pytest.param(None, "null", id="null"),
    pytest.param(True, "boolean", id="a boolean"),
]


@pytest.mark.parametrize("value, jq_type", NOT_A_STRING)
def test_a_migrated_that_is_not_a_string_is_refused_naming_migrated_and_changes_nothing(
    tmp_path, value, jq_type
):
    chain = (
        a.release_chain()
        .with_current("R2")
        .with_migration("R2")
        .build(tmp_path / "releases")
    )
    root = a.repo().with_release_installed(chain, "R1").build(tmp_path / "repo")
    stamp_bytes = stamped_with(root, value)
    before = tree_snapshot(root)

    ran = run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS)

    assert observe(root, ran, before, stamp_bytes) == refusal(
        migrated_lines=(
            f"refusing: .beads/workflow-project-setup.json migrated has type {jq_type}, must be a string; nothing was written",
        )
    )
