"""Black-box tests of the beads step of script/install.

Black-box only, with no unit layer beneath it for the wiring: the step is
sh glue around beads-plan (its rules have unit tests in
test_beads_plan_unit.py) and around bd. Each case runs the installer as a
subprocess against a repo built in tmp_path and reads the repo back.

bd is a sh shim on PATH (shims.fake_bd_env): the effect of bd happens
outside the repo's files, so the test reads the shim's call log. That read
is a deliberate exception to "compare only state", not a default; the calls
(which ones ran, in which order, and which did not) are part of the story.

The shim mirrors the real bd (contract/test_beads_init_read.py and
contract/test_beads_hooks_read.py pin that): bd init leaves a config of
comments only, the prefix is not set through bd, so the install appends the
issue-prefix line itself; bd hooks install --beads is the last bd call of the
step (its effects are tested in test_install_hooks_blackbox.py), so the
repos here are git repos, as the hooks step needs.

Cases: the fresh install with a picked prefix (the invariant), a typed prefix
that is taken, a partial config, a partial config without a prefix (the line
is appended, also after a config without a final newline), a differing key,
a step that fails (a table over the three bd steps), --prefix on an installed
repo, and no prefix with no config (the step is skipped). The "no" of the
story is the agent's and has no script-level case.
"""

from dataclasses import dataclass, replace

import pytest

from project_setup import a
from project_setup.installer import API_AND_WEB_AREAS, run_install
from project_setup.readback import tree_drift, tree_snapshot
from project_setup.shims import (
    AUTO_COMMIT_CALL,
    BD_INIT_CONFIG,
    HOOKS_INSTALL_CALL,
    INIT_CALL,
    REMOTE_LIST_CALL,
    SHARED_SERVER_CALL,
    bd_calls_path,
    fake_bd_env,
    shared_home,
)

pytestmark = pytest.mark.slow

PREFIX_SH = 'issue-prefix: "sh"\n'
SHARED_SERVER_TRUE = "dolt:\n    shared-server: true\n"
AUTO_COMMIT_ON = '    auto-commit: "on"\n'
EVERYTHING_WRITTEN = (
    ".beads/PRIME.md",
    ".beads/workflow-project-areas.json",
    ".beads/workflow-project-setup.json",
    "CLAUDE.md",
    "script/context",
)
INSTALL_WRITES = (
    "script/context",
    ".beads/PRIME.md",
    ".beads/workflow-project-areas.json",
    ".beads/workflow-project-setup.json",
)


@dataclass(frozen=True)
class BeadsInstall:
    exit_code: int
    bd_calls: tuple
    config: object
    beads_dir_exists: bool
    output_holds_needle: bool
    output_holds_bd_output: bool
    wrote: tuple


def beads_install(**overrides):
    return replace(
        BeadsInstall(
            exit_code=0,
            bd_calls=(
                INIT_CALL,
                SHARED_SERVER_CALL,
                AUTO_COMMIT_CALL,
                HOOKS_INSTALL_CALL,
                REMOTE_LIST_CALL,
            ),
            config=BD_INIT_CONFIG + PREFIX_SH + SHARED_SERVER_TRUE + AUTO_COMMIT_ON,
            beads_dir_exists=True,
            output_holds_needle=True,
            output_holds_bd_output=False,
            wrote=EVERYTHING_WRITTEN,
        ),
        **overrides,
    )


def wrote(root):
    """The files the install's later steps write, by name; CLAUDE.md counts when it gained a block."""
    claude_changed = (root / "CLAUDE.md").read_text() != a.bd_init_claude_md()
    found = [relative for relative in INSTALL_WRITES if (root / relative).exists()] + (
        ["CLAUDE.md"] if claude_changed else []
    )
    return tuple(sorted(found))


def config_of(root):
    path = root / ".beads" / "config.yaml"
    return path.read_text() if path.is_file() else None


def bd_calls_of(tmp_path):
    path = bd_calls_path(tmp_path)
    return tuple(path.read_text().splitlines()) if path.exists() else ()


def beads_install_of(start, tmp_path, args, needle="", fail_on="", taken=()):
    root = start.build(tmp_path / "repo")
    env = fake_bd_env(tmp_path, shared_home(tmp_path, *taken), fail_on)

    ran = run_install(
        root, "--areas", API_AND_WEB_AREAS, *args, "--remote", "skip", env=env
    )

    return BeadsInstall(
        exit_code=ran.exit_code,
        bd_calls=bd_calls_of(tmp_path),
        config=config_of(root),
        beads_dir_exists=(root / ".beads").exists(),
        output_holds_needle=needle in ran.output,
        output_holds_bd_output="boom" in ran.output,
        wrote=wrote(root),
    )


def test_a_fresh_install_with_prefix_sh_inits_beads_and_adds_auto_commit_before_the_rest(
    tmp_path,
):
    got = beads_install_of(
        a.repo().without_beads_dir().with_git_repo(), tmp_path, ("--prefix", "sh")
    )

    assert got == beads_install()


def test_a_typed_prefix_that_is_taken_is_refused_before_any_bd_call_or_write(tmp_path):
    got = beads_install_of(
        a.repo().without_beads_dir().with_git_repo(),
        tmp_path,
        ("--prefix", "wf"),
        needle='"wf" is already used on the shared dolt server',
        taken=("wf",),
    )

    assert got == beads_install(
        exit_code=1, bd_calls=(), config=None, beads_dir_exists=False, wrote=()
    )


def test_a_partial_config_gets_auto_commit_added_with_its_prefix_kept_and_no_init(
    tmp_path,
):
    start = a.repo().with_git_repo().with_beads_config(a.beads_config(prefix="wf"))

    got = beads_install_of(start, tmp_path, ())

    assert got == beads_install(
        bd_calls=(AUTO_COMMIT_CALL, HOOKS_INSTALL_CALL),
        config=a.beads_config(prefix="wf") + AUTO_COMMIT_ON,
    )


def test_a_partial_config_without_shared_server_gets_only_that_key_added(tmp_path):
    config = a.beads_config(prefix="wf", shared_server=None, auto_commit="on")
    start = a.repo().with_git_repo().with_beads_config(config)

    got = beads_install_of(start, tmp_path, ())

    assert got == beads_install(
        bd_calls=(SHARED_SERVER_CALL, HOOKS_INSTALL_CALL),
        config=config + "    shared-server: true\n",
    )


def test_a_partial_config_without_a_prefix_gets_the_issue_prefix_line_appended_and_no_bd_call(
    tmp_path,
):
    config = a.beads_config(prefix=None, auto_commit="on")
    start = a.repo().with_git_repo().with_beads_config(config)

    got = beads_install_of(start, tmp_path, ("--prefix", "sh"))

    assert got == beads_install(
        bd_calls=(HOOKS_INSTALL_CALL,), config=config + PREFIX_SH
    )


def test_a_config_without_a_final_newline_gets_one_before_the_issue_prefix_line(
    tmp_path,
):
    config = a.beads_config(prefix=None, auto_commit="on").rstrip("\n")
    start = a.repo().with_git_repo().with_beads_config(config)

    got = beads_install_of(start, tmp_path, ("--prefix", "sh"))

    assert got == beads_install(
        bd_calls=(HOOKS_INSTALL_CALL,), config=config + "\n" + PREFIX_SH
    )


def test_a_config_with_auto_commit_batch_keeps_it_and_runs_no_bd_call(tmp_path):
    config = a.beads_config(prefix="wf", auto_commit="batch")
    start = a.repo().with_git_repo().with_beads_config(config)

    got = beads_install_of(start, tmp_path, ())

    assert got == beads_install(bd_calls=(HOOKS_INSTALL_CALL,), config=config)


def test_an_install_with_no_prefix_and_no_config_skips_the_beads_step(tmp_path):
    got = beads_install_of(a.repo(), tmp_path, ())

    assert got == beads_install(bd_calls=(), config=None)


BD_INITIALISED_CALLS = (
    REMOTE_LIST_CALL,
    SHARED_SERVER_CALL,
    AUTO_COMMIT_CALL,
    HOOKS_INSTALL_CALL,
    REMOTE_LIST_CALL,
)


@pytest.mark.parametrize(
    "args",
    [
        pytest.param((), id="no prefix"),
        pytest.param(("--prefix", "sh"), id="the same prefix again"),
    ],
)
def test_a_bd_initialised_repo_keeps_its_prefix_runs_no_init_and_appends_issue_prefix(
    tmp_path, args
):
    start = a.repo().with_git_repo().with_bd_initialised("sh")

    got = beads_install_of(start, tmp_path, args, taken=("sh",))

    assert got == beads_install(bd_calls=BD_INITIALISED_CALLS)


def test_a_different_prefix_on_a_bd_initialised_repo_is_refused_before_any_bd_call_or_write(
    tmp_path,
):
    start = a.repo().with_git_repo().with_bd_initialised("sh")

    got = beads_install_of(
        start,
        tmp_path,
        ("--prefix", "so"),
        needle='already initialised with prefix "sh"',
        taken=("sh",),
    )

    assert got == beads_install(
        exit_code=1, bd_calls=(), config=BD_INIT_CONFIG, wrote=()
    )


FAILING_STEPS = [
    pytest.param(
        "init",
        'step "bd init" failed',
        (INIT_CALL,),
        None,
        id="bd init",
    ),
    pytest.param(
        "config set dolt.shared-server",
        'step "bd config set dolt.shared-server" failed',
        (INIT_CALL, SHARED_SERVER_CALL),
        BD_INIT_CONFIG + PREFIX_SH,
        id="bd config set dolt.shared-server",
    ),
    pytest.param(
        "config set dolt.auto-commit",
        'step "bd config set dolt.auto-commit" failed',
        (INIT_CALL, SHARED_SERVER_CALL, AUTO_COMMIT_CALL),
        BD_INIT_CONFIG + PREFIX_SH + SHARED_SERVER_TRUE,
        id="bd config set dolt.auto-commit",
    ),
]


@pytest.mark.parametrize("fail_on, needle, calls, config", FAILING_STEPS)
def test_a_failing_bd_step_is_named_with_its_output_and_no_later_step_runs(
    tmp_path, fail_on, needle, calls, config
):
    got = beads_install_of(
        a.repo().without_beads_dir().with_git_repo(),
        tmp_path,
        ("--prefix", "sh"),
        needle=needle,
        fail_on=fail_on,
    )

    assert got == beads_install(
        exit_code=1,
        bd_calls=calls,
        config=config,
        output_holds_bd_output=True,
        wrote=(),
    )


@dataclass(frozen=True)
class Untouched:
    exit_code: int
    bd_calls: tuple
    drift: tuple
    output_is_unknown_argument: bool


def test_prefix_on_an_installed_repo_exits_2_with_a_message_and_writes_nothing(
    tmp_path,
):
    root = a.repo().with_committed_install().build(tmp_path / "repo")
    env = fake_bd_env(tmp_path, shared_home(tmp_path))
    before = tree_snapshot(root)

    ran = run_install(root, "--areas", API_AND_WEB_AREAS, "--prefix", "sh", env=env)

    assert Untouched(
        exit_code=ran.exit_code,
        bd_calls=bd_calls_of(tmp_path),
        drift=tree_drift(before, tree_snapshot(root)),
        output_is_unknown_argument="unknown argument" in ran.output,
    ) == Untouched(exit_code=2, bd_calls=(), drift=(), output_is_unknown_argument=False)
