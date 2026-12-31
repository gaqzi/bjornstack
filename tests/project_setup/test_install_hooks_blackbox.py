"""Black-box tests of the hooks step of script/install.

Black-box only for the wiring: the step is sh glue around hooks-plan (its
rules have unit tests in test_hooks_plan_unit.py) and around bd and git.
Each case runs the installer as a subprocess against a git repo built in
tmp_path and reads the repo back (git config, .beads/hooks, settings.json).

bd is the sh shim of shims.fake_bd_env, which mirrors the real bd
(contract/test_beads_hooks_read.py pins that): `bd hooks install --beads`
makes the five hook files and sets core.hooksPath to an absolute path, which
the install then replaces with the literal .beads/hooks. The shim's call log
is read as part of the state, as in test_install_beads_blackbox.py: the
order of the bd calls and the ones that did not run are part of the story.

Cases: the fresh install (the invariant), a table over the start states
(an existing hooksPath, an own pre-commit hook, a PreToolUse hook, settings
that already hold the prime hook, a write that is refused because mktemp
fails, a write that is refused because the final mv fails, a failing
bd hooks install, a plan error), a partial config (the step runs with it),
and no prefix with no config (the step does not run). The git config of the
test's machine is kept out of the runs.

Real bd writes no .claude/settings.json (contract/test_beads_hooks_read.py),
so the fresh repo has none and the invariant is the file created holding only
the prime hook. "A missing settings file is created" is therefore the default
and has no row of its own; the invariant covers it.
"""

import subprocess
from dataclasses import dataclass, replace

import pytest

from project_setup import a
from project_setup.installer import API_AND_WEB_AREAS, run_install
from project_setup.readback import SettingsState, lines_holding, settings_state
from project_setup.shims import (
    AUTO_COMMIT_CALL,
    BEADS_HOOK_FILES,
    HOOKS_INSTALL_CALL,
    INIT_CALL,
    REMOTE_LIST_CALL,
    SHARED_SERVER_CALL,
    bd_calls_path,
    fake_bd_env,
    mv_failing_on_calls,
    shared_home,
)

pytestmark = pytest.mark.slow

OWN_PRE_COMMIT = b"#!/bin/sh\necho our own pre-commit\n"
REFUSAL = (
    "install: could not write .claude/settings.json; add this hook to it yourself:"
)
BEFORE_THE_BACKUP_PLAN = (
    INIT_CALL,
    SHARED_SERVER_CALL,
    AUTO_COMMIT_CALL,
    HOOKS_INSTALL_CALL,
)
FIRST_RUN_CALLS = (*BEFORE_THE_BACKUP_PLAN, REMOTE_LIST_CALL)
NO_GLOBAL_GIT_CONFIG = {"GIT_CONFIG_GLOBAL": "/dev/null", "GIT_CONFIG_NOSYSTEM": "1"}
SESSION_START_ONLY = """\
{
  "hooks": {
    "SessionStart": [
      {
        "matcher": "",
        "hooks": [
          {
            "type": "command",
            "command": "bd prime --hook-json"
          }
        ]
      }
    ]
  }
}
"""
PRE_TOOL_USE_AND_SESSION_START = """\
{
  "hooks": {
    "PreToolUse": [
      {
        "matcher": "Bash",
        "hooks": [
          {
            "type": "command",
            "command": "./check.sh"
          }
        ]
      }
    ],
    "SessionStart": [
      {
        "matcher": "",
        "hooks": [
          {
            "type": "command",
            "command": "bd prime --hook-json"
          }
        ]
      }
    ]
  }
}
"""
NOT_JSON = "{not json"
SESSION_START_ENTRY = """\
{
  "matcher": "",
  "hooks": [
    {
      "type": "command",
      "command": "bd prime --hook-json"
    }
  ]
}
"""


@dataclass(frozen=True)
class HooksInstall:
    exit_code: int
    bd_calls: tuple
    hooks_path: object
    beads_hook_files: tuple
    own_pre_commit: object
    settings: SettingsState
    beads_markers_in_claude_md: int
    stamp_written: bool
    beads_dir_exists: bool
    says_nothing_was_written: bool
    names_failed_step: bool
    shows_bd_output: bool
    hook_shown_after_refusal: str
    leftover_settings_temp_files: tuple


def hooks_install(**overrides):
    return replace(
        HooksInstall(
            exit_code=0,
            bd_calls=FIRST_RUN_CALLS,
            hooks_path=".beads/hooks",
            beads_hook_files=BEADS_HOOK_FILES,
            own_pre_commit=None,
            settings=SettingsState("file", SESSION_START_ONLY),
            beads_markers_in_claude_md=0,
            stamp_written=True,
            beads_dir_exists=True,
            says_nothing_was_written=False,
            names_failed_step=False,
            shows_bd_output=False,
            hook_shown_after_refusal="",
            leftover_settings_temp_files=(),
        ),
        **overrides,
    )


def fresh():
    """A git repo with no .beads, no CLAUDE.md and no settings file, as real bd init --skip-agents leaves it (it writes none)."""
    return (
        a.repo()
        .without_beads_dir()
        .without_claude_md()
        .without_settings()
        .with_git_repo()
    )


def not_a_repo():
    return a.repo().without_beads_dir().without_claude_md()


def git_config_of(root, key):
    done = subprocess.run(
        ["git", "-C", str(root), "config", "--local", "--get", key],
        capture_output=True,
        text=True,
        check=False,
    )
    return done.stdout.strip() if done.returncode == 0 else None


def beads_hook_files_of(root):
    directory = root / ".beads" / "hooks"
    return (
        tuple(sorted(p.name for p in directory.iterdir())) if directory.is_dir() else ()
    )


def own_pre_commit_of(root):
    path = root / ".git" / "hooks" / "pre-commit"
    return path.read_bytes() if path.is_file() else None


def beads_markers_in(root):
    path = root / "CLAUDE.md"
    return lines_holding(
        path.read_text() if path.is_file() else "", "BEGIN BEADS INTEGRATION"
    )


def hook_shown_after(output, line):
    """The lines after the line, up to and including the first closing brace at column 0; "" when the line is not in the output."""
    lines = output.splitlines()
    after = lines[lines.index(line) + 1 :] if line in lines else []
    block = after[: after.index("}") + 1] if "}" in after else []
    return "".join(f"{text}\n" for text in block)


def settings_temp_files_of(root):
    return tuple(sorted(p.name for p in (root / ".claude").glob(".settings.json.*")))


def no_extra_env(tmp_path):
    return {}


def mv_failing_on_settings(tmp_path):
    """The mv shim failing the one move onto .claude/settings.json, with the bd shim's PATH still ahead of it."""
    mv = mv_failing_on_calls(tmp_path, ("*/.claude/settings.json", 1))
    return {"PATH": mv["PATH"]}


def hooks_install_of(
    start, tmp_path, args=("--prefix", "sh"), fail_on="", extra_env=no_extra_env
):
    root = start.build(tmp_path / "repo")
    bd_env = fake_bd_env(tmp_path, shared_home(tmp_path), fail_on)
    more = extra_env(tmp_path)
    env = {
        **bd_env,
        **NO_GLOBAL_GIT_CONFIG,
        **more,
        "PATH": ":".join(
            [bd_env["PATH"].split(":")[0], more.get("PATH", bd_env["PATH"])]
        ),
    }

    ran = run_install(
        root, "--areas", API_AND_WEB_AREAS, *args, "--remote", "skip", env=env
    )

    calls_path = bd_calls_path(tmp_path)
    return HooksInstall(
        exit_code=ran.exit_code,
        bd_calls=tuple(calls_path.read_text().splitlines())
        if calls_path.exists()
        else (),
        hooks_path=git_config_of(root, "core.hooksPath"),
        beads_hook_files=beads_hook_files_of(root),
        own_pre_commit=own_pre_commit_of(root),
        settings=settings_state(root),
        beads_markers_in_claude_md=beads_markers_in(root),
        stamp_written=(root / ".beads" / "workflow-project-setup.json").exists(),
        beads_dir_exists=(root / ".beads").exists(),
        says_nothing_was_written="nothing was written" in ran.output,
        names_failed_step='install: step "bd hooks install" failed' in ran.output,
        shows_bd_output="boom" in ran.output,
        hook_shown_after_refusal=hook_shown_after(ran.output, REFUSAL),
        leftover_settings_temp_files=settings_temp_files_of(root),
    )


def test_a_fresh_install_with_a_prefix_installs_beads_git_hooks_after_the_beads_step(
    tmp_path,
):
    got = hooks_install_of(fresh(), tmp_path)

    assert got == hooks_install()


PLAN_ERROR = {
    "exit_code": 1,
    "bd_calls": (),
    "hooks_path": None,
    "beads_hook_files": (),
    "stamp_written": False,
    "beads_dir_exists": False,
    "says_nothing_was_written": True,
}

ROWS = [
    pytest.param(
        fresh().with_git_config("core.hooksPath", ".husky"),
        {},
        hooks_install(),
        id="an existing hooksPath is replaced by .beads/hooks",
    ),
    pytest.param(
        fresh().with_file_bytes(".git/hooks/pre-commit", OWN_PRE_COMMIT),
        {},
        hooks_install(own_pre_commit=OWN_PRE_COMMIT),
        id="an existing .git/hooks/pre-commit is left byte-unchanged",
    ),
    pytest.param(
        fresh().with_settings(a.settings().pre_tool_use_only().build()),
        {},
        hooks_install(settings=SettingsState("file", PRE_TOOL_USE_AND_SESSION_START)),
        id="a PreToolUse hook is kept and the prime hook added",
    ),
    pytest.param(
        fresh().with_settings(a.bd_init_settings()),
        {},
        hooks_install(settings=SettingsState("file", a.bd_init_settings())),
        id="settings that already hold the prime hook are left byte-unchanged",
    ),
    pytest.param(
        fresh()
        .with_settings(a.settings().pre_tool_use_only().build())
        .with_read_only_directory(".claude"),
        {},
        hooks_install(
            settings=SettingsState("file", a.settings().pre_tool_use_only().build()),
            hook_shown_after_refusal=SESSION_START_ENTRY,
        ),
        id="a refused settings write because mktemp fails shows only the prime hook entry and the install still finishes",
    ),
    pytest.param(
        fresh().with_settings(a.settings().pre_tool_use_only().build()),
        {"extra_env": mv_failing_on_settings},
        hooks_install(
            settings=SettingsState("file", a.settings().pre_tool_use_only().build()),
            hook_shown_after_refusal=SESSION_START_ENTRY,
        ),
        id="a refused settings write because the final mv fails shows only the prime hook entry, leaves no temp file and the install still finishes",
    ),
    pytest.param(
        fresh(),
        {"fail_on": "hooks install"},
        hooks_install(
            exit_code=1,
            bd_calls=BEFORE_THE_BACKUP_PLAN,
            hooks_path=None,
            beads_hook_files=(),
            settings=SettingsState("absent", None),
            stamp_written=False,
            names_failed_step=True,
            shows_bd_output=True,
        ),
        id="a failing bd hooks install is named with its output and nothing after it runs",
    ),
    pytest.param(
        not_a_repo(),
        {},
        hooks_install(
            settings=SettingsState("file", a.bd_init_settings()), **PLAN_ERROR
        ),
        id="a plan error for a directory that is not a git repo stops before any bd call",
    ),
    pytest.param(
        fresh().with_settings(NOT_JSON),
        {},
        hooks_install(settings=SettingsState("file", NOT_JSON), **PLAN_ERROR),
        id="a plan error for unparseable settings stops before any bd call",
    ),
]


@pytest.mark.parametrize("start, args, expected", ROWS)
def test_the_hooks_step_over_these_start_states(tmp_path, start, args, expected):
    got = hooks_install_of(start, tmp_path, **args)

    assert got == expected


def test_a_partial_config_runs_the_hooks_step_after_its_missing_keys(tmp_path):
    start = (
        a.repo()
        .without_claude_md()
        .with_git_repo()
        .with_beads_config(a.beads_config(prefix="wf"))
    )

    got = hooks_install_of(start, tmp_path, args=())

    assert got == hooks_install(
        bd_calls=(AUTO_COMMIT_CALL, HOOKS_INSTALL_CALL),
        settings=SettingsState("file", a.bd_init_settings()),
    )


def test_an_install_with_no_prefix_and_no_config_runs_no_hooks_step(tmp_path):
    start = a.repo().without_claude_md().with_git_repo()

    got = hooks_install_of(start, tmp_path, args=())

    assert got == hooks_install(
        bd_calls=(),
        hooks_path=None,
        beads_hook_files=(),
        settings=SettingsState("file", a.bd_init_settings()),
    )


def test_a_written_settings_file_is_named_in_one_line_of_the_output(tmp_path):
    root = fresh().without_settings().build(tmp_path / "repo")
    env = {**fake_bd_env(tmp_path, shared_home(tmp_path)), **NO_GLOBAL_GIT_CONFIG}

    ran = run_install(
        root,
        "--areas",
        API_AND_WEB_AREAS,
        "--prefix",
        "sh",
        "--remote",
        "skip",
        env=env,
    )

    naming_it = [
        line
        for line in ran.output.splitlines()
        if ".claude/settings.json" in line and "not found" not in line
    ]
    assert len(naming_it) == 1
