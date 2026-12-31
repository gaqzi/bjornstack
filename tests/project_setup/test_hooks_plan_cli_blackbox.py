"""Black-box tests of the hooks-plan command line: its wiring, not its rules.

The rules (hooks path status, which hook files are named, the session hook
statuses and the settings text that follows) have unit tests in
test_hooks_plan_unit.py. These cases run the real script on real repos and
prove what a unit test cannot: core.hooksPath and the hooks dir are read
through git, the settings file is read from disk, and a directory that is not
a git repo, or a settings file that is not a regular file or not UTF-8,
comes out as an "error" in the JSON with exit 0.
"""

import json
import subprocess

import pytest

from project_setup import a
from project_setup.scripts import SKILL_DIR, env_without_beads

pytestmark = pytest.mark.slow

HOOKS_PLAN = SKILL_DIR / "script" / "hooks-plan"


def plan_of(tmp_path, repo):
    code, plan, _ = plan_and_root_of(tmp_path, repo)
    return code, plan


def git_config_of(root, key):
    done = subprocess.run(
        ["git", "-C", str(root), "config", "--local", "--get", key],
        capture_output=True,
        text=True,
        check=False,
    )
    return done.stdout.strip()


def plan_and_root_of(tmp_path, repo):
    root = repo.build(tmp_path / "shop")
    done = subprocess.run(
        [str(HOOKS_PLAN), "--repo", str(root)],
        capture_output=True,
        text=True,
        env=env_without_beads(),
        check=False,
    )
    return done.returncode, json.loads(done.stdout), root


def test_a_git_repo_with_hooks_path_husky_and_a_pre_commit_hook_shows_both_in_the_plan_and_keeps_them(
    tmp_path,
):
    repo = (
        a.repo()
        .with_git_repo()
        .with_git_config("core.hooksPath", ".husky")
        .with_file_text(".git/hooks/pre-commit", "#!/bin/sh\n")
    )

    code, plan, root = plan_and_root_of(tmp_path, repo)

    assert (
        code,
        plan["error"],
        plan["core_hooks_path"],
        plan["git_hooks_files"],
        git_config_of(root, "core.hooksPath"),
        (root / ".git" / "hooks" / "pre-commit").read_bytes(),
    ) == (
        0,
        None,
        {"wanted": ".beads/hooks", "now": ".husky", "status": "replaces"},
        [".git/hooks/pre-commit"],
        ".husky",
        b"#!/bin/sh\n",
    )


def test_a_directory_that_is_not_a_git_repo_gives_an_error_in_the_plan(tmp_path):
    code, plan = plan_of(tmp_path, a.repo())

    assert (code, "not a git repository" in plan["error"]) == (0, True)


@pytest.mark.parametrize(
    "repo, fragment",
    [
        pytest.param(
            a.repo().with_git_repo().with_fifo_settings(),
            "not a regular file",
            id="a fifo settings file",
        ),
        pytest.param(
            a.repo().with_git_repo().with_directory(".claude/settings.json"),
            "not a regular file",
            id="a directory in place of the settings file",
        ),
    ],
)
def test_a_settings_path_that_is_not_a_regular_file_gives_an_error_in_the_plan(
    tmp_path, repo, fragment
):
    code, plan = plan_of(tmp_path, repo)

    assert (code, fragment in plan["error"]) == (0, True)


def test_a_settings_file_that_is_not_utf8_gives_an_error_in_the_plan(tmp_path):
    repo = (
        a.repo().with_git_repo().with_file_bytes(".claude/settings.json", b"\xff\xfe{}")
    )

    code, plan = plan_of(tmp_path, repo)

    assert (code, plan["error"] is not None) == (0, True)
