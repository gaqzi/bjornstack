"""Black-box tests of the backup-plan command line: its wiring, not its rules.

The rules (url conversion, statuses, the sync block of config.yaml, which
answers conflict with an origin) have unit tests in test_backup_plan_unit.py.
These cases run the real script on real repos with a shim bd and prove what a
unit test cannot: the origin is read through git, a repo with no .beads has no
current remote, with .beads/metadata.json the current remote is read through
`bd dolt remote list --json` (the entry named origin) and config.yaml from
disk, and a bd that fails or prints no JSON comes out as an "error" in the
JSON with exit 0. The shim bd is checked against real bd by the contract tests.
"""

import json
import subprocess

import pytest

from project_setup import a
from project_setup.scripts import SKILL_DIR, env_without_beads
from project_setup.shims import (
    FAKE_DOLT_REMOTES,
    REMOTE_LIST_CALL,
    bd_calls_path,
    bd_listing_dolt_remotes,
    bd_printing,
    fake_bd_env,
    shared_home,
)

pytestmark = pytest.mark.slow

BACKUP_PLAN = SKILL_DIR / "script" / "backup-plan"
SSH_ORIGIN = "git@github.com:me/shop.git"
SHIM_URL = "git+ssh://shim.example/distinctive/remote.git"


def plan_of(tmp_path, repo, *args, bd_env=None):
    root = repo.build(tmp_path / "shop")
    env = {**env_without_beads(), **(bd_env or {})}
    done = subprocess.run(
        [str(BACKUP_PLAN), "--repo", str(root), *args],
        capture_output=True,
        text=True,
        env=env,
        check=False,
    )
    return done.returncode, json.loads(done.stdout)


def initialised_repo():
    return a.repo().with_git_repo().with_bd_initialised("sh")


def test_a_git_origin_is_read_through_git_and_with_no_beads_dir_there_is_no_current_remote(
    tmp_path,
):
    repo = (
        a.repo()
        .without_beads_dir()
        .with_git_repo()
        .with_git_config("remote.origin.url", SSH_ORIGIN)
    )

    code, plan = plan_of(tmp_path, repo)

    assert (code, plan["error"], plan["origin"], plan["remote"]) == (
        0,
        None,
        SSH_ORIGIN,
        {
            "name": "origin",
            "wanted": "git+ssh://git@github.com/me/shop.git",
            "now": None,
            "status": "add",
        },
    )


def test_an_existing_different_dolt_origin_is_shown_as_replaced_and_the_plan_writes_nothing(
    tmp_path,
):
    old = "git+ssh://git@github.com/me/old.git"
    repo = (
        initialised_repo()
        .with_git_config("remote.origin.url", SSH_ORIGIN)
        .with_file_text(FAKE_DOLT_REMOTES, f"origin {old}\n")
    )
    bd_env = fake_bd_env(tmp_path, shared_home(tmp_path))

    _, plan = plan_of(tmp_path, repo, bd_env=bd_env)
    calls = bd_calls_path(tmp_path).read_text().splitlines()
    listed = subprocess.run(
        ["bd", "dolt", "remote", "list", "--json"],
        cwd=tmp_path / "shop",
        env={**env_without_beads(), **bd_env},
        capture_output=True,
        text=True,
        check=True,
    )

    assert (
        plan["remote"],
        [(r["name"], r["url"]) for r in json.loads(listed.stdout)],
        calls,
    ) == (
        {
            "name": "origin",
            "wanted": "git+ssh://git@github.com/me/shop.git",
            "now": old,
            "status": "replaces",
        },
        [("origin", old)],
        [REMOTE_LIST_CALL],
    )


def test_a_repo_with_no_origin_and_no_answer_asks(tmp_path):
    code, plan = plan_of(tmp_path, a.repo().with_git_repo())

    assert (code, plan["error"], plan["origin"], plan["remote"]["status"]) == (
        0,
        None,
        None,
        "ask",
    )


def test_with_no_git_origin_no_answer_and_a_dolt_origin_already_set_the_plan_keeps_it(
    tmp_path,
):
    listed = [{"name": "origin", "url": SHIM_URL}]

    code, plan = plan_of(
        tmp_path,
        initialised_repo(),
        bd_env=bd_listing_dolt_remotes(tmp_path, listed),
    )

    assert (code, plan["error"], plan["remote"]) == (
        0,
        None,
        {"name": "origin", "wanted": SHIM_URL, "now": SHIM_URL, "status": "keep"},
    )


def test_with_beads_metadata_the_current_remote_is_the_origin_entry_bd_lists(tmp_path):
    listed = [
        {"name": "upstream", "url": "git+ssh://other.example/up.git"},
        {"name": "origin", "url": SHIM_URL},
    ]

    code, plan = plan_of(
        tmp_path,
        initialised_repo(),
        "--remote",
        "skip",
        bd_env=bd_listing_dolt_remotes(tmp_path, listed),
    )

    assert (code, plan["error"], plan["remote"]["now"]) == (0, None, SHIM_URL)


def test_with_beads_metadata_and_no_remote_listed_there_is_no_current_remote(tmp_path):
    code, plan = plan_of(
        tmp_path,
        initialised_repo(),
        "--remote",
        "skip",
        bd_env=bd_listing_dolt_remotes(tmp_path, []),
    )

    assert (code, plan["error"], plan["remote"]["now"]) == (0, None, None)


def test_the_sync_remote_is_read_from_config_yaml_on_disk(tmp_path):
    repo = initialised_repo().with_beads_config(
        'sync:\n    remote: "git+ssh://disk.example/cfg.git"\n'
    )

    code, plan = plan_of(
        tmp_path,
        repo,
        "--remote",
        "skip",
        bd_env=bd_listing_dolt_remotes(tmp_path, []),
    )

    assert (code, plan["sync_remote"]["now"]) == (
        0,
        "git+ssh://disk.example/cfg.git",
    )


@pytest.mark.parametrize(
    "bd_env",
    [
        pytest.param(lambda tmp: bd_printing(tmp, "boom", 1), id="bd exits 1"),
        pytest.param(
            lambda tmp: bd_printing(tmp, "not json", 0), id="bd prints no json"
        ),
    ],
)
def test_a_bd_that_fails_or_prints_no_json_gives_an_error_naming_bd_in_the_plan(
    tmp_path, bd_env
):
    code, plan = plan_of(
        tmp_path, initialised_repo(), "--remote", "skip", bd_env=bd_env(tmp_path)
    )

    assert (code, "bd" in (plan["error"] or "")) == (0, True)


def test_a_directory_that_is_not_a_git_repo_gives_an_error_in_the_plan(tmp_path):
    code, plan = plan_of(tmp_path, a.repo())

    assert (code, "not a git repository" in plan["error"]) == (0, True)


def test_a_missing_repo_argument_exits_2(tmp_path):
    done = subprocess.run(
        [str(BACKUP_PLAN)],
        capture_output=True,
        text=True,
        env=env_without_beads(),
        check=False,
    )

    assert done.returncode == 2
