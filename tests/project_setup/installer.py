"""Running script/install as a subprocess, the way the skill runs it.

The run is bounded: 20 s, then the whole process group is killed and the
result has exit code 124, so a hang (a FIFO read, a jq waiting on input)
fails the case with a clear result instead of hanging the suite.

`env` on run_install and run_install_from is a dict merged over the base
environment (for example PROJECT_SETUP_RELEASES). run_install_on_chain sets
PROJECT_SETUP_RELEASES to a release chain for the run.

A new install behaviour gets its own test_install_<behaviour>_blackbox.py
(a dataclass for the observed state, a factory, a table of rows); start
states go on a.repo() (RepoBuilder), not into the test file.
"""

import os
import signal
import subprocess
from dataclasses import dataclass

from project_setup import a
from project_setup.scripts import FORMATTER_RELEASE, SKILL_DIR, env_without_beads

INSTALL = SKILL_DIR / "script" / "install"
TIMED_OUT = 124
LIMIT_SECONDS = 20

API_AND_WEB_AREAS = (
    a.areas()
    .with_area("api", dirs=["src/api/"])
    .with_area("web", dirs=["src/web/"])
    .text()
)


@dataclass(frozen=True)
class Ran:
    exit_code: int
    output: str


def _run(argv, cwd, tmpdir, env):
    """Runs argv in cwd with TMPDIR set, both inside the test's tmp dir; env is merged over the base."""
    base = {**env_without_beads(), "TMPDIR": str(tmpdir), **(env or {})}
    process = subprocess.Popen(
        argv,
        cwd=cwd,
        env=base,
        stdin=subprocess.DEVNULL,
        stdout=subprocess.PIPE,
        stderr=subprocess.STDOUT,
        text=True,
        errors="replace",
        start_new_session=True,
    )
    try:
        output, _ = process.communicate(timeout=LIMIT_SECONDS)
    except subprocess.TimeoutExpired:
        os.killpg(process.pid, signal.SIGKILL)
        output, _ = process.communicate()
        return Ran(TIMED_OUT, output)
    return Ran(process.returncode, output)


def run_install(repo, *args, env=None):
    """script/install --to <repo> <args>, started in the repo's parent (the test's tmp dir)."""
    tmp = repo.parent
    return _run(
        [str(INSTALL), "--to", str(repo), *args], cwd=str(tmp), tmpdir=tmp, env=env
    )


def run_install_from(cwd, *args, env=None):
    """script/install <args> with no --to, started in cwd; TMPDIR is cwd's parent."""
    return _run([str(INSTALL), *args], cwd=str(cwd), tmpdir=cwd.parent, env=env)


def run_install_on_chain(root, chain, *args, env=None):
    """script/install --to <root> <args> against the release chain at chain (a path or a name)."""
    return run_install(
        root, *args, env={**(env or {}), "PROJECT_SETUP_RELEASES": str(chain)}
    )


def install_formatter_release(root, *args, env=None):
    """An install naming the newest release that ships script/fmt, areas api and web."""
    return run_install(
        root,
        "--areas",
        API_AND_WEB_AREAS,
        "--release",
        FORMATTER_RELEASE,
        *args,
        env=env,
    )


def install_with_areas(repo):
    return run_install(repo, "--areas", API_AND_WEB_AREAS)
