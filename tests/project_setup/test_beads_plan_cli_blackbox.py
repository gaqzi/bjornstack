"""Black-box tests of the beads-plan command line: its wiring, not its rules.

The rules (candidates, prefix checks, write statuses) have unit tests in
test_beads_plan_unit.py. These cases run the real script and prove what
a unit test cannot: --dolt-dir is read as a directory of taken prefixes, the
plan comes out as JSON on stdout, and an unset HOME with no --dolt-dir exits 1.
"""

import json
import subprocess

import pytest

from project_setup import a
from project_setup.scripts import SKILL_DIR, env_without_beads
from project_setup.shims import dolt_dir

pytestmark = pytest.mark.slow

BEADS_PLAN = SKILL_DIR / "script" / "beads-plan"


def plan_of(tmp_path, *args, repo=None):
    root = (repo or a.repo()).build(tmp_path / "shop")
    done = subprocess.run(
        [str(BEADS_PLAN), "--repo", str(root), *args],
        capture_output=True,
        text=True,
        env=env_without_beads(),
        check=False,
    )
    return done.returncode, json.loads(done.stdout)


def test_a_dolt_dir_holding_wf_makes_prefix_wf_an_error_in_the_json_plan(tmp_path):
    dolt = dolt_dir(tmp_path, "wf", "bd_3d")

    code, plan = plan_of(tmp_path, "--prefix", "wf", "--dolt-dir", str(dolt))

    assert (code, plan["error"]) == (
        0,
        '"wf" is already used on the shared dolt server',
    )


def test_a_dolt_dir_holding_sh_leaves_so_as_the_first_candidate_for_shop(tmp_path):
    dolt = dolt_dir(tmp_path, "sh")

    code, plan = plan_of(tmp_path, "--dolt-dir", str(dolt))

    assert (code, plan["candidates"][0]) == (0, "so")


def test_with_no_home_and_no_dolt_dir_the_plan_exits_1_naming_home(tmp_path):
    root = a.repo().build(tmp_path / "shop")
    env = {k: v for k, v in env_without_beads().items() if k != "HOME"}

    done = subprocess.run(
        [str(BEADS_PLAN), "--repo", str(root), "--prefix", "sh"],
        capture_output=True,
        text=True,
        env=env,
        check=False,
    )

    assert (done.returncode, "HOME is not set" in done.stderr, done.stdout) == (
        1,
        True,
        "",
    )


def test_a_metadata_json_database_is_the_repos_prefix_even_though_the_dolt_dir_holds_it(
    tmp_path,
):
    dolt = dolt_dir(tmp_path, "sh")

    code, plan = plan_of(
        tmp_path, "--dolt-dir", str(dolt), repo=a.repo().with_bd_initialised("sh")
    )

    assert (code, plan["candidates"], plan["error"], plan["writes"][0]) == (
        0,
        [],
        None,
        {"key": "issue-prefix", "wanted": "sh", "current": None, "status": "add"},
    )


def test_a_metadata_json_that_cannot_be_read_exits_1_with_a_message(tmp_path):
    root = (
        a.repo()
        .with_file_text(".beads/metadata.json", "{not json")
        .build(tmp_path / "shop")
    )

    done = subprocess.run(
        [str(BEADS_PLAN), "--repo", str(root)],
        capture_output=True,
        text=True,
        env=env_without_beads(),
        check=False,
    )

    assert (done.returncode, "cannot read .beads/metadata.json" in done.stderr) == (
        1,
        True,
    )
