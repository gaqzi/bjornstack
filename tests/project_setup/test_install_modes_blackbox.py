"""Black-box tests of script/install keeping the mode of PRIME.md and CLAUDE.md.

Black-box only, with no unit layer beneath it: the installer is a sh script
with no functions to call, so its one entry point is the command line. The
file is small because the rule is one: a file the user edits keeps its mode
on every path. Both files are written as a temp file renamed over the
target, so the temp file must be given the target's mode; the rows are the
upgrade that runs through and the two places a failed upgrade restores them.

The default state is a repo installed at R1 whose PRIME.md is 0640 and whose
CLAUDE.md is 0664, neither the 0644 a new temp file would get.
"""

import pytest

from project_setup import a
from project_setup.installer import API_AND_WEB_AREAS, run_install_on_chain
from project_setup.readback import mode_of
from project_setup.shims import mv_failing_on_calls

pytestmark = pytest.mark.slow

PRIME_TARGET = "*/.beads/PRIME.md"
CLAUDE_TARGET = "*/CLAUDE.md"
STAMP_TARGET = "*/.beads/workflow-project-setup.json"

KEPT = ("-rw-r-----", "-rw-rw-r--")


def repo_with_modes(tmp_path):
    """R1 <- R2, R2 current; the repo at R1 with PRIME.md at 0640 and CLAUDE.md at 0664."""
    chain = a.release_chain().with_current("R2").build(tmp_path / "releases")
    root = (
        a.repo()
        .with_release_installed(chain, "R1")
        .with_own_notes_above_prime_block()
        .build(tmp_path / "repo")
    )
    (root / ".beads" / "PRIME.md").chmod(0o640)
    (root / "CLAUDE.md").chmod(0o664)
    return chain, root


def modes_after(tmp_path, *rules):
    chain, root = repo_with_modes(tmp_path)

    run_install_on_chain(
        root,
        chain,
        "--areas",
        API_AND_WEB_AREAS,
        env=mv_failing_on_calls(tmp_path, *rules) if rules else None,
    )

    return (mode_of(root / ".beads" / "PRIME.md"), mode_of(root / "CLAUDE.md"))


def test_an_upgrade_that_runs_through_keeps_the_modes_of_prime_md_and_claude_md(
    tmp_path,
):
    assert modes_after(tmp_path) == KEPT


def test_an_upgrade_whose_stamp_write_fails_restores_prime_md_and_claude_md_with_their_modes(
    tmp_path,
):
    assert modes_after(tmp_path, (STAMP_TARGET, 1)) == KEPT


def test_an_upgrade_whose_claude_md_write_fails_restores_prime_md_with_its_mode(
    tmp_path,
):
    assert modes_after(tmp_path, (CLAUDE_TARGET, 1)) == KEPT
