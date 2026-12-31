"""Black-box tests of the backup step of script/install.

Black-box only for the wiring: the step is sh glue around backup-plan (its
rules have unit tests in test_backup_plan_unit.py and test_backup_plan_cli_
blackbox.py) and around bd. Each case runs the installer as a subprocess
against a git repo built in tmp_path and reads the repo back.

bd is the sh shim of shims.fake_bd_env, which mirrors the real bd 1.3.3
(contract/test_dolt_remote_read.py pins that): `bd init` in a git repo with an
origin adds the dolt remote origin and sets sync.remote itself, `bd dolt
remote add` refuses the derived url of an https, http, ssh or scp-like
origin without --allow-git-origin and accepts that of a path or file://
origin. The shim's call log is read as part of the state, as in
test_install_hooks_blackbox.py: which dolt and config calls ran, in which
order, is the story. The dolt remotes are read back by asking the shim
`bd dolt remote list --json` after the install, as the maintainer would.

The backup step is the last part of the beads step, so it runs after the
hooks step: backup-plan runs before the first bd call (a plan error or an
unanswered remote exits 1 with nothing written) and again after the hooks
step, when bd init has set what it sets. The call log therefore ends with the
second `bd dolt remote list --json` of backup-plan. These cases assume the
backup plan runs after beads-plan and hooks-plan, so that a refusal by those
still happens before any bd call.

Cases: the fresh install with a scp-like origin (the invariant), and a table
over the other start states (an https origin, a local path origin, no origin with --remote, no
origin with --remote skip, a different existing dolt origin that is replaced,
no origin and no answer, no origin with a dolt origin already set, --remote skip with an origin, a failing push). The
git config of the test's machine is kept out of the runs.
"""

import json
import subprocess
from dataclasses import dataclass, replace

import pytest

from project_setup import a
from project_setup.installer import API_AND_WEB_AREAS, run_install
from project_setup.shims import (
    AUTO_COMMIT_CALL,
    FAKE_DOLT_REMOTES,
    HOOKS_INSTALL_CALL,
    INIT_CALL,
    PUSH_CALL,
    REMOTE_LIST_CALL,
    SHARED_SERVER_CALL,
    bd_calls_path,
    fake_bd_env,
    shared_home,
)

pytestmark = pytest.mark.slow

NO_GLOBAL_GIT_CONFIG = {"GIT_CONFIG_GLOBAL": "/dev/null", "GIT_CONFIG_NOSYSTEM": "1"}
SCP_ORIGIN = "git@github.com:me/shop.git"
HTTPS_ORIGIN = "https://github.com/me/shop.git"
SSH_REMOTE = "git+ssh://git@github.com/me/shop.git"
HTTPS_REMOTE = "git+https://github.com/me/shop.git"
LOCAL_ORIGIN = "/srv/git/shop.git"
LOCAL_REMOTE = "git+file:///srv/git/shop.git"
OLD_REMOTE = "git+ssh://git@github.com/me/old.git"
TOKEN = "ghp_distinctivetoken"
TOKEN_ORIGIN = f"https://x-access-token:{TOKEN}@github.com/me/shop.git"
BEFORE_THE_BACKUP = (
    INIT_CALL,
    SHARED_SERVER_CALL,
    AUTO_COMMIT_CALL,
    HOOKS_INSTALL_CALL,
    REMOTE_LIST_CALL,
)
BD_INITIALISED_BEFORE_THE_BACKUP = (
    REMOTE_LIST_CALL,
    SHARED_SERVER_CALL,
    AUTO_COMMIT_CALL,
    HOOKS_INSTALL_CALL,
    REMOTE_LIST_CALL,
)


def add_call(url):
    return f"dolt remote add origin {url} --allow-git-origin"


def sync_call(url):
    return f"config set sync.remote {url}"


@dataclass(frozen=True)
class BackupInstall:
    exit_code: int
    bd_calls: tuple
    dolt_remotes: tuple
    sync_remote: object
    beads_dir_exists: bool
    areas_file_written: bool
    stamp_written: bool
    says_backup_skipped: bool
    says_nothing_was_written: bool
    asks_for_remote_argument: bool
    names_failed_push: bool
    shows_bd_output: bool


def backup_install(**overrides):
    return replace(
        BackupInstall(
            exit_code=0,
            bd_calls=(*BEFORE_THE_BACKUP, PUSH_CALL),
            dolt_remotes=(("origin", SSH_REMOTE),),
            sync_remote=SSH_REMOTE,
            beads_dir_exists=True,
            areas_file_written=True,
            stamp_written=True,
            says_backup_skipped=False,
            says_nothing_was_written=False,
            asks_for_remote_argument=False,
            names_failed_push=False,
            shows_bd_output=False,
        ),
        **overrides,
    )


def shop(origin=SCP_ORIGIN):
    """A git repo with no .beads and the given git origin; no origin when None."""
    start = a.repo().without_beads_dir().with_git_repo()
    return (
        start if origin is None else start.with_git_config("remote.origin.url", origin)
    )


def shop_with_old_dolt_origin():
    """A repo bd init has already run in, whose dolt remote origin is not the git origin's."""
    return (
        a.repo()
        .with_git_repo()
        .with_git_config("remote.origin.url", SCP_ORIGIN)
        .with_bd_initialised("sh")
        .with_file_text(FAKE_DOLT_REMOTES, f"origin {OLD_REMOTE}\n")
    )


def shop_with_dolt_origin_and_no_git_origin():
    """A repo with no git origin that bd init has already run in, with a dolt remote origin set."""
    return (
        a.repo()
        .with_git_repo()
        .with_bd_initialised("sh")
        .with_file_text(FAKE_DOLT_REMOTES, f"origin {OLD_REMOTE}\n")
    )


def sync_remote_of(root):
    path = root / ".beads" / "config.yaml"
    lines = path.read_text().splitlines() if path.is_file() else []
    after = lines[lines.index("sync:") + 1 :] if "sync:" in lines else []
    return after[0].split(": ", 1)[1].strip('"') if after else None


def dolt_remotes_of(root, env):
    """What `bd dolt remote list --json` shows in the repo, as (name, url) pairs; () before bd init."""
    if not (root / ".beads" / "metadata.json").exists():
        return ()
    done = subprocess.run(
        ["bd", "dolt", "remote", "list", "--json"],
        cwd=root,
        env=env,
        capture_output=True,
        text=True,
        check=True,
    )
    return tuple((r["name"], r["url"]) for r in json.loads(done.stdout))


def backup_install_of(start, tmp_path, args=("--prefix", "sh"), fail_on="", taken=()):
    root = start.build(tmp_path / "repo")
    bd_env = fake_bd_env(tmp_path, shared_home(tmp_path, *taken), fail_on)
    env = {**bd_env, **NO_GLOBAL_GIT_CONFIG}

    ran = run_install(root, "--areas", API_AND_WEB_AREAS, *args, env=env)

    calls_path = bd_calls_path(tmp_path)
    calls = tuple(calls_path.read_text().splitlines()) if calls_path.exists() else ()
    return BackupInstall(
        exit_code=ran.exit_code,
        bd_calls=calls,
        dolt_remotes=dolt_remotes_of(root, {**env, "BD_SHIM_FAIL": ""}),
        sync_remote=sync_remote_of(root),
        beads_dir_exists=(root / ".beads").exists(),
        areas_file_written=(root / ".beads" / "workflow-project-areas.json").exists(),
        stamp_written=(root / ".beads" / "workflow-project-setup.json").exists(),
        says_backup_skipped="backup skipped" in ran.output,
        says_nothing_was_written="nothing was written" in ran.output,
        asks_for_remote_argument="--remote <url|skip>" in ran.output,
        names_failed_push='install: step "bd dolt push" failed' in ran.output,
        shows_bd_output="boom" in ran.output,
    )


def test_a_fresh_install_in_a_repo_with_a_scp_like_origin_backs_up_to_the_origin_as_git_ssh(
    tmp_path,
):
    got = backup_install_of(shop(), tmp_path, args=("--prefix", "sh"))

    assert got == backup_install()


NOTHING_WRITTEN = {
    "exit_code": 1,
    "bd_calls": (),
    "dolt_remotes": (),
    "sync_remote": None,
    "beads_dir_exists": False,
    "areas_file_written": False,
    "stamp_written": False,
    "says_nothing_was_written": True,
}

ROWS = [
    pytest.param(
        shop(HTTPS_ORIGIN),
        ("--prefix", "sh"),
        {},
        backup_install(
            dolt_remotes=(("origin", HTTPS_REMOTE),), sync_remote=HTTPS_REMOTE
        ),
        id="an https origin gives a git+https remote and sync.remote",
    ),
    pytest.param(
        shop(LOCAL_ORIGIN),
        ("--prefix", "sh"),
        {},
        backup_install(
            bd_calls=(*BEFORE_THE_BACKUP, sync_call(LOCAL_REMOTE), PUSH_CALL),
            dolt_remotes=(("origin", LOCAL_REMOTE),),
            sync_remote=LOCAL_REMOTE,
        ),
        id="a local path origin gives a git+file remote and rewrites the raw sync.remote bd init left to it",
    ),
    pytest.param(
        shop(None),
        ("--prefix", "sh", "--remote", SCP_ORIGIN),
        {},
        backup_install(
            bd_calls=(
                *BEFORE_THE_BACKUP,
                add_call(SSH_REMOTE),
                sync_call(SSH_REMOTE),
                PUSH_CALL,
            ),
        ),
        id="no origin and a --remote url adds the remote, sets sync.remote and pushes",
    ),
    pytest.param(
        shop(None),
        ("--prefix", "sh", "--remote", "skip"),
        {},
        backup_install(
            bd_calls=BEFORE_THE_BACKUP,
            dolt_remotes=(),
            sync_remote=None,
            says_backup_skipped=True,
        ),
        id="no origin and --remote skip configures no remote, says so and still finishes the install",
    ),
    pytest.param(
        shop_with_old_dolt_origin(),
        (),
        {"taken": ("sh",)},
        backup_install(
            bd_calls=(
                *BD_INITIALISED_BEFORE_THE_BACKUP,
                "dolt remote remove origin",
                add_call(SSH_REMOTE),
                sync_call(SSH_REMOTE),
                PUSH_CALL,
            ),
        ),
        id="a different existing dolt origin is replaced by the git origin's after the install",
    ),
    pytest.param(
        shop_with_dolt_origin_and_no_git_origin(),
        (),
        {"taken": ("sh",)},
        backup_install(
            bd_calls=(
                *BD_INITIALISED_BEFORE_THE_BACKUP,
                sync_call(OLD_REMOTE),
                PUSH_CALL,
            ),
            dolt_remotes=(("origin", OLD_REMOTE),),
            sync_remote=OLD_REMOTE,
        ),
        id="no git origin, no --remote and a dolt origin already set keeps it, sets sync.remote and pushes",
    ),
    pytest.param(
        shop(None),
        ("--prefix", "sh"),
        {},
        backup_install(asks_for_remote_argument=True, **NOTHING_WRITTEN),
        id="no origin and no --remote exits 1 before any write and says to pass --remote",
    ),
    pytest.param(
        shop(TOKEN_ORIGIN),
        ("--prefix", "sh"),
        {},
        backup_install(**NOTHING_WRITTEN),
        id="an origin that carries a token is refused before any write",
    ),
    pytest.param(
        shop(),
        ("--prefix", "sh", "--remote", "skip"),
        {},
        backup_install(**NOTHING_WRITTEN),
        id="--remote skip with a git origin is refused before any write",
    ),
    pytest.param(
        shop(None),
        ("--prefix", "sh", "--remote", SCP_ORIGIN),
        {"fail_on": PUSH_CALL},
        backup_install(
            exit_code=1,
            bd_calls=(
                *BEFORE_THE_BACKUP,
                add_call(SSH_REMOTE),
                sync_call(SSH_REMOTE),
                PUSH_CALL,
            ),
            areas_file_written=False,
            stamp_written=False,
            names_failed_push=True,
            shows_bd_output=True,
        ),
        id="a failing first push exits 1 with bd's error, keeps the remote and writes no areas file or stamp",
    ),
]


@pytest.mark.parametrize("start, args, kwargs, expected", ROWS)
def test_the_backup_step_over_these_start_states(
    tmp_path, start, args, kwargs, expected
):
    got = backup_install_of(start, tmp_path, args=args, **kwargs)

    assert got == expected


def test_a_refused_origin_with_a_token_is_not_repeated_in_the_output(tmp_path):
    root = shop(TOKEN_ORIGIN).build(tmp_path / "repo")
    env = {**fake_bd_env(tmp_path, shared_home(tmp_path)), **NO_GLOBAL_GIT_CONFIG}

    ran = run_install(root, "--areas", API_AND_WEB_AREAS, "--prefix", "sh", env=env)

    assert TOKEN not in ran.output


def test_the_shim_bd_writes_sync_remote_quoted_and_nested_as_real_bd_does(tmp_path):
    root = a.repo().with_git_repo().with_bd_initialised("sh").build(tmp_path / "repo")
    env = fake_bd_env(tmp_path, shared_home(tmp_path))

    subprocess.run(
        ["bd", "config", "set", "sync.remote", SSH_REMOTE],
        cwd=root,
        env=env,
        check=True,
    )

    config = (root / ".beads" / "config.yaml").read_text()
    assert f'sync:\n    remote: "{SSH_REMOTE}"\n' in config
