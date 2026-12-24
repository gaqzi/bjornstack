"""script/bootstrap, black-box: the real script, run by subprocess in a tmp tree.

script/bootstrap finds the repo root from its own path, so each case copies
the real script (keeping its executable bit) and the real inputs.sh, and runs
it as an executable from an unrelated directory. nix, uv, claude, direnv and
bd are stubs on PATH, and FLAKE_DEV_SHELL is bjornstack unless the case is outside
the flake shell (the re-run and no-nix cases). direnv has four modes: loading
(the default for every case), blocked, failing, and absent (no direnv on PATH
at all). bd is only looked for, never run, and a case without it has no bd on
PATH, the machine's own included: in the flake shell the script then exits 1
before it runs or creates anything. A stub holds state in files the case sets
up and fails any call the case did not set up (decision bs-jsqm). No real claude, login or trust
prompt ever runs. The stub claude simulates the owner: `claude auth login` logs
in, and `claude` with no arguments writes the case's trust config, each only
when the case says the prompt takes.

Every case is one run compared as one value, an Outcome. The default case is
a fresh machine: no login, no trust, so both prompts run. Other
cases override only what differs. The file is small because there is no lower
layer: the script is a thin coordinator over five tools. The "no eval arm"
scenario is the default case's calls and repo_tree (setup.sh never runs, no
tmp/evals), so it has no case of its own.
"""

import os
import shutil
import subprocess
from dataclasses import dataclass, replace
from pathlib import Path

import pytest

pytestmark = pytest.mark.slow

REPO = Path(__file__).resolve().parents[2]
HARNESS = "evals/story-definition/harness"
EVALS_REL = "workspace/bjornstack-evals"
STATUS = "claude auth status key=unset token=unset"
LOGIN = "claude auth login"
INSTALL = ("uv sync --locked",)
NIX_NOT_FOUND = (
    "bootstrap: nix not found; install it from https://nixos.org/download"
    " and enable flakes\n"
)
DIRENV_NOT_FOUND = (
    "bootstrap: direnv not found; install it and hook it into your shell"
    " so cd loads the dev shell\n"
)
DIRENV_NOT_LOADING = "bootstrap: direnv does not load the dev shell; run: direnv allow\n"
BD_NOT_FOUND = (
    "bootstrap: bd not found; eval runs with --seed need it;"
    " reload the dev shell, which provides it\n"
)
DIRENV_NOISE = "direnv-noise"
DIRENV_PROBE = "direnv probe"
REPO_TREE = (
    f"{HARNESS}/inputs.sh",
    f"{HARNESS}/setup.sh",
    "script/bootstrap",
)

NIX = """#!/bin/sh
case "$*" in
"develop -c script/bootstrap") echo "nix $* cwd=$(pwd -P)" >> @LOG@ ;;
*) echo "nix stub: unexpected call: $*" >&2; exit 99 ;;
esac
"""

UV = """#!/bin/sh
case "$*" in
"sync --locked") echo "uv sync --locked" >> @LOG@ ;;
*) echo "uv stub: unexpected call: $*" >&2; exit 99 ;;
esac
"""

CLAUDE = """#!/bin/sh
case "$*" in
"auth status")
  k=unset; t=unset
  [ -n "${ANTHROPIC_API_KEY+x}" ] && k=set
  [ -n "${CLAUDE_CODE_OAUTH_TOKEN+x}" ] && t=set
  echo "claude auth status key=$k token=$t" >> @LOG@
  [ -e @STATE@/logged_in ] || [ $k = set ] || [ $t = set ]
  ;;
"auth login")
  echo "claude auth login" >> @LOG@
  [ -e @STATE@/login_aborts ] && exit 130
  if [ -e @STATE@/on_login ]; then touch @STATE@/logged_in; fi
  ;;
"")
  echo "claude cwd=$(pwd -P)" >> @LOG@
  echo "key=${ANTHROPIC_API_KEY-unset} token=${CLAUDE_CODE_OAUTH_TOKEN-unset}" > @STATE@/trust_env
  [ -e @STATE@/trust_aborts ] && exit 1
  if [ -e @STATE@/on_trust ]; then
    cat @STATE@/on_trust > "${CLAUDE_CONFIG_DIR:-$HOME}/.claude.json"
  fi
  ;;
*) echo "claude stub: unexpected call: $*" >&2; exit 99 ;;
esac
"""

# Unlike the others, DIRENV logs unexpected calls to @LOG@, not stderr: the
# script discards the probe's stderr. It logs the probe only when blocked or
# failing, so the loading default leaves every other case's calls unchanged.
DIRENV = """#!/bin/sh
case "$*" in
"exec . printenv FLAKE_DEV_SHELL")
  read -r mode < @STATE@/direnv_mode
  echo "direnv: direnv-noise" >&2
  case "$mode" in
  blocked)
    echo "direnv probe" >> @LOG@
    echo "direnv: error .envrc is blocked, run direnv allow" >&2
    echo "direnv-noise"
    exit 1
    ;;
  failing)
    echo "direnv probe" >> @LOG@
    echo "direnv-noise"
    echo "direnv: error loading .envrc" >&2
    exit 0
    ;;
  esac
  [ -z "${FLAKE_DEV_SHELL+x}" ] && echo bjornstack
  ;;
*) echo "direnv stub: unexpected call: $*" >> @LOG@; exit 99 ;;
esac
"""

# Like DIRENV, BD logs to @LOG@, so any run of it shows in the case's calls.
BD = """#!/bin/sh
echo "bd stub: unexpected call: $*" >> @LOG@
exit 99
"""

SETUP = """#!/bin/sh
echo "setup.sh ran" >> @LOG@
mkdir -p "$(dirname "$0")/../../../tmp/evals"
"""


@dataclass(frozen=True)
class Outcome:
    failed: bool
    named: tuple
    calls: tuple
    home: dict
    repo_tree: tuple


def dirs(*rels):
    return {rel: None for rel in rels}


LIVE_DIRS = dirs("workspace", EVALS_REL, f"{EVALS_REL}/live")


def trust_json(path):
    return f'{{"projects":{{"{path}":{{"hasTrustDialogAccepted":true}}}}}}\n'


def outcome(tmp_path, home, **overrides):
    """A fresh machine: both prompts run and take, in order, everything is built."""
    live = live_of(tmp_path)
    fresh = Outcome(
        failed=False,
        named=(),
        calls=INSTALL + (STATUS, LOGIN, STATUS, f"claude cwd={live}"),
        home=home,
        repo_tree=REPO_TREE,
    )
    return replace(fresh, **overrides)


def snapshot(root):
    return {
        str(p.relative_to(root)): (None if p.is_dir() else p.read_text())
        for p in sorted(root.rglob("*"))
    }


def lay_out(tmp_path):
    root = tmp_path / "repo"
    harness = root / HARNESS
    harness.mkdir(parents=True)
    (root / "script").mkdir()
    shutil.copy2(REPO / "script" / "bootstrap", root / "script" / "bootstrap")
    shutil.copy2(REPO / HARNESS / "inputs.sh", harness / "inputs.sh")
    return root


def lay_out_stubs(tmp_path, log, state, nix, direnv, bd):
    bin_dir = tmp_path / "bin"
    bin_dir.mkdir()
    for name, text in (("uv", UV), ("claude", CLAUDE)):
        write_exec(bin_dir / name, text, log, state)
    if bd:
        write_exec(bin_dir / "bd", BD, log, state)
    if nix:
        write_exec(bin_dir / "nix", NIX, log, state)
    if direnv != "absent":
        write_exec(bin_dir / "direnv", DIRENV, log, state)
        (state / "direnv_mode").write_text(direnv)
    return bin_dir


def lay_out_tools_without_nix(tmp_path):
    """A directory holding only dirname, and no nix.

    The script exits at its nix check, before any stub runs; it needs
    dirname to find its own path, and /bin/sh comes from the shebang.
    """
    tools = tmp_path / "tools"
    tools.mkdir()
    (tools / "dirname").symlink_to(shutil.which("dirname"))
    return tools


def lay_out_minimal_tools(tmp_path):
    """A directory holding the tools the script and stubs run, no direnv, no bd."""
    tools = tmp_path / "tools"
    tools.mkdir()
    for name in ("dirname", "mkdir", "cat", "touch", "env", "printenv", "jq"):
        (tools / name).symlink_to(shutil.which(name))
    return tools


def write_exec(path, text, log, state):
    path.write_text(text.replace("@LOG@", str(log)).replace("@STATE@", str(state)))
    path.chmod(0o755)


def run_bootstrap(
    tmp_path,
    *,
    logged_in=False,
    login_takes=True,
    trusted_dir=None,
    trust_takes=True,
    login_aborts=False,
    trust_aborts=False,
    nix=True,
    direnv="loading",
    bd=True,
    flake_dev_shell="bjornstack",
    live_exists=False,
    evals_home=EVALS_REL,
    env=None,
):
    """Return (before, done, after): the HOME snapshots around one run, and the process."""
    home = tmp_path.resolve() / "home"
    home.mkdir()
    log, state = tmp_path / "calls.log", tmp_path / "state"
    state.mkdir()
    log.write_text("")
    if logged_in:
        (state / "logged_in").write_text("")
    if login_aborts:
        (state / "login_aborts").write_text("")
    if trust_aborts:
        (state / "trust_aborts").write_text("")
    if login_takes:
        (state / "on_login").write_text("")
    live = home / evals_home / "live"
    if live_exists:
        live.mkdir(parents=True)
    if trust_takes:
        (state / "on_trust").write_text(trust_json(live))
    if trusted_dir is not None:
        (home / ".claude.json").write_text(trust_json(home / trusted_dir))
    root = lay_out(tmp_path)
    write_exec(root / HARNESS / "setup.sh", SETUP, log, state)
    bin_dir = lay_out_stubs(tmp_path, log, state, nix, direnv, bd)
    (tmp_path / "elsewhere").mkdir()
    base = {
        k: v
        for k, v in os.environ.items()
        if k
        not in (
            "ANTHROPIC_API_KEY",
            "CLAUDE_CODE_OAUTH_TOKEN",
            "CLAUDE_CONFIG_DIR",
            "IN_NIX_SHELL",
            "FLAKE_DEV_SHELL",
        )
        and not k.startswith("BJORNSTACK_")
    }
    if not nix:
        path = lay_out_tools_without_nix(tmp_path)
    elif direnv == "absent" or not bd:
        path = lay_out_minimal_tools(tmp_path)
    else:
        path = os.environ["PATH"]
    run_env = {
        **base,
        "HOME": str(home),
        "PATH": f"{bin_dir}:{path}",
        # Any nix shell sets IN_NIX_SHELL; only this flake sets FLAKE_DEV_SHELL.
        "IN_NIX_SHELL": "impure",
        **({"FLAKE_DEV_SHELL": flake_dev_shell} if flake_dev_shell else {}),
        **(env or {}),
    }
    before = snapshot(home)
    done = subprocess.run(
        [str(root / "script" / "bootstrap")],
        cwd=tmp_path / "elsewhere",
        env=run_env,
        capture_output=True,
        text=True,
        check=False,
    )
    calls = tuple(log.read_text().splitlines())
    return before, done, calls, snapshot(home), root


def observed(done, calls, after, root):
    lines = [l for l in done.stderr.lower().splitlines() if l.strip()]
    last = lines[-1] if lines else ""
    return Outcome(
        failed=done.returncode != 0,
        named=tuple(w for w in ("login", "trust") if w in last),
        calls=calls,
        home=after,
        repo_tree=tuple(
            sorted(str(p.relative_to(root)) for p in root.rglob("*") if p.is_file())
        ),
    )


def bootstrap(tmp_path, **machine):
    _, done, calls, after, root = run_bootstrap(tmp_path, **machine)
    return observed(done, calls, after, root)


def fresh_home(live):
    return {**LIVE_DIRS, ".claude.json": trust_json(live)}


def live_of(tmp_path, evals_home=EVALS_REL):
    return tmp_path.resolve() / "home" / evals_home / "live"


def test_a_fresh_machine_installs_tools_then_prompts_login_then_trust_and_builds_no_eval_arm(
    tmp_path,
):
    want = outcome(tmp_path, home=fresh_home(live_of(tmp_path)))

    assert bootstrap(tmp_path) == want


def test_with_only_login_missing_it_prompts_login_and_not_trust(tmp_path):
    live = live_of(tmp_path)

    got = bootstrap(
        tmp_path,
        live_exists=True,
        trusted_dir=f"{EVALS_REL}/live",
        trust_takes=False,
    )

    assert got == outcome(
        tmp_path,
        home={**LIVE_DIRS, ".claude.json": trust_json(live)},
        calls=INSTALL + (STATUS, LOGIN, STATUS),
    )


def test_with_only_trust_missing_it_prompts_in_the_live_folder_and_not_login(tmp_path):
    live = live_of(tmp_path)

    got = bootstrap(tmp_path, logged_in=True, live_exists=True)

    assert got == outcome(
        tmp_path,
        home=fresh_home(live),
        calls=INSTALL + (STATUS, f"claude cwd={live}"),
    )


def test_trust_inherited_from_a_trusted_parent_counts_as_trusted(tmp_path):
    parent_only = {**LIVE_DIRS, ".claude.json": trust_json(
        tmp_path.resolve() / "home" / "workspace"
    )}

    got = bootstrap(
        tmp_path,
        logged_in=True,
        live_exists=True,
        trusted_dir="workspace",
        trust_takes=False,
    )

    assert got == outcome(
        tmp_path,
        home=parent_only, calls=INSTALL + (STATUS,)
    )


def test_with_everything_in_place_it_prompts_nothing_and_changes_no_file_under_home(
    tmp_path,
):
    before, done, calls, after, root = run_bootstrap(
        tmp_path,
        logged_in=True,
        live_exists=True,
        trusted_dir=f"{EVALS_REL}/live",
        login_takes=False,
        trust_takes=False,
    )

    assert observed(done, calls, after, root) == outcome(
        tmp_path,
        home=before, calls=INSTALL + (STATUS,)
    )


def test_a_login_that_did_not_take_exits_non_zero_naming_login(tmp_path):
    got = bootstrap(
        tmp_path,
        live_exists=True,
        trusted_dir=f"{EVALS_REL}/live",
        login_takes=False,
    )

    assert got == outcome(
        tmp_path,
        failed=True,
        named=("login",),
        calls=INSTALL + (STATUS, LOGIN, STATUS),
        home={
            **LIVE_DIRS,
            ".claude.json": trust_json(live_of(tmp_path)),
        },
    )


def test_a_trust_that_did_not_take_exits_non_zero_naming_trust(tmp_path):
    live = live_of(tmp_path)

    got = bootstrap(tmp_path, logged_in=True, trust_takes=False)

    assert got == outcome(
        tmp_path,
        failed=True,
        named=("trust",),
        calls=INSTALL + (STATUS, f"claude cwd={live}"),
        home=LIVE_DIRS,
    )


def test_bjornstack_evals_home_moves_the_live_folder_and_its_trust(tmp_path):
    live = live_of(tmp_path, "custom/evals")

    got = bootstrap(
        tmp_path,
        evals_home="custom/evals",
        env={"BJORNSTACK_EVALS_HOME": str(tmp_path.resolve() / "home/custom/evals")},
    )

    assert got == outcome(
        tmp_path,
        home={
            **dirs("custom", "custom/evals", "custom/evals/live"),
            ".claude.json": trust_json(live),
        },
        calls=INSTALL + (STATUS, LOGIN, STATUS, f"claude cwd={live}"),
    )


def test_an_api_key_or_oauth_token_in_the_callers_env_is_not_seen_by_the_login_check(
    tmp_path,
):
    live = live_of(tmp_path)

    got = bootstrap(
        tmp_path,
        env={"ANTHROPIC_API_KEY": "sk-leaked", "CLAUDE_CODE_OAUTH_TOKEN": "tok-leaked"},
    )

    assert got == outcome(tmp_path, home=fresh_home(live))


def test_an_api_key_or_oauth_token_in_the_callers_env_is_not_seen_by_the_trust_prompt(
    tmp_path,
):
    run_bootstrap(
        tmp_path,
        logged_in=True,
        live_exists=True,
        env={"ANTHROPIC_API_KEY": "sk-leaked", "CLAUDE_CODE_OAUTH_TOKEN": "tok-leaked"},
    )

    seen = (tmp_path / "state" / "trust_env").read_text()

    assert seen == "key=unset token=unset\n", "expected the trust prompt to see no key or token"


def test_a_login_prompt_that_exits_non_zero_still_exits_non_zero_naming_login(tmp_path):
    got = bootstrap(
        tmp_path,
        live_exists=True,
        trusted_dir=f"{EVALS_REL}/live",
        login_aborts=True,
    )

    assert got == outcome(
        tmp_path,
        failed=True,
        named=("login",),
        calls=INSTALL + (STATUS, LOGIN),
        home={**LIVE_DIRS, ".claude.json": trust_json(live_of(tmp_path))},
    )


def test_a_trust_prompt_that_exits_non_zero_still_exits_non_zero_naming_trust(tmp_path):
    live = live_of(tmp_path)

    got = bootstrap(tmp_path, logged_in=True, trust_aborts=True)

    assert got == outcome(
        tmp_path,
        failed=True,
        named=("trust",),
        calls=INSTALL + (STATUS, f"claude cwd={live}"),
        home=LIVE_DIRS,
    )


def test_a_machine_without_nix_exits_1_saying_how_to_install_it(tmp_path):
    _, done, calls, after, root = run_bootstrap(tmp_path, nix=False, flake_dev_shell=None)

    got = observed(done, calls, after, root)

    assert (got, done.returncode, done.stderr) == (
        outcome(tmp_path, failed=True, calls=(), home={}),
        1,
        NIX_NOT_FOUND,
    )


@pytest.mark.parametrize(
    ("flake_dev_shell", "bd"),
    [(None, False), ("other", True)],
    ids=["no-flake-shell-and-no-bd", "other-flake-shell"],
)
def test_outside_the_flake_shell_it_reruns_itself_through_nix_develop(
    tmp_path, flake_dev_shell, bd
):
    got = bootstrap(tmp_path, flake_dev_shell=flake_dev_shell, bd=bd)

    root = tmp_path.resolve() / "repo"
    assert got == outcome(
        tmp_path,
        calls=(f"nix develop -c script/bootstrap cwd={root}",),
        home={},
    )


def test_with_direnv_not_installed_it_finishes_normally_then_says_how_to_install_it(
    tmp_path,
):
    _, done, calls, after, root = run_bootstrap(tmp_path, direnv="absent")

    got = observed(done, calls, after, root)

    assert (got, done.returncode, done.stderr) == (
        outcome(tmp_path, home=fresh_home(live_of(tmp_path))),
        0,
        DIRENV_NOT_FOUND,
    )


@pytest.mark.parametrize("direnv", ["blocked", "failing"])
def test_with_direnv_not_loading_the_dev_shell_it_finishes_normally_then_says_to_allow_it(
    tmp_path, direnv
):
    _, done, calls, after, root = run_bootstrap(tmp_path, direnv=direnv)

    got = observed(done, calls, after, root)

    assert (got, done.returncode, done.stderr, DIRENV_NOISE in done.stdout) == (
        outcome(
            tmp_path,
            home=fresh_home(live_of(tmp_path)),
            calls=outcome(tmp_path, home={}).calls + (DIRENV_PROBE,),
        ),
        0,
        DIRENV_NOT_LOADING,
        False,
    )


def test_with_direnv_loading_the_dev_shell_it_says_nothing_about_direnv(tmp_path):
    live = live_of(tmp_path)

    _, done, _, _, _ = run_bootstrap(tmp_path)

    assert (done.returncode, done.stderr, done.stdout) == (
        0,
        "",
        "bootstrap: claude is not logged in; running 'claude auth login'\n"
        f"bootstrap: Claude Code does not trust {live};"
        " choose 'Yes, I trust this folder', then /exit\n",
    )


def test_in_the_flake_shell_without_bd_it_exits_1_before_doing_anything_and_says_so(
    tmp_path,
):
    _, done, calls, after, root = run_bootstrap(tmp_path, bd=False)

    got = observed(done, calls, after, root)

    assert (got, done.returncode, done.stderr) == (
        outcome(tmp_path, failed=True, calls=(), home={}),
        1,
        BD_NOT_FOUND,
    )


@pytest.mark.parametrize("direnv", ["blocked", "absent"])
def test_a_step_that_failed_prints_no_direnv_warning(tmp_path, direnv):
    live = live_of(tmp_path)

    _, done, calls, after, root = run_bootstrap(
        tmp_path, logged_in=True, trust_takes=False, direnv=direnv
    )

    got = observed(done, calls, after, root)

    assert (got, "direnv" in done.stderr.lower()) == (
        outcome(
            tmp_path,
            failed=True,
            named=("trust",),
            calls=INSTALL + (STATUS, f"claude cwd={live}"),
            home=LIVE_DIRS,
        ),
        False,
    )
