"""Resources only: the git driver, "fake" or "real", that a contract case runs against.

Every case under this folder is marked `dispatch_scripts`, and every contract
case is marked `slow` (the real git half is over 50 ms, and the pair share a
body), so the default run leaves them out and --full or
script/test --include=dispatch_scripts runs them.
"""

import signal
from pathlib import Path

import pytest

from dispatch_scripts.git_driver import FakeGitDriver, RealGit
from dispatch_scripts.script_shim import (
    CLEANUP_SCRIPT,
    REBASE_SCRIPT,
    GitOnly,
    load_script,
)
from dispatch_scripts.suspected_flaky import (  # noqa: F401
    check_suspected_flaky,
    pytest_runtest_makereport,
)

HERE = Path(__file__).parent
CONTRACT = HERE / "contract"
DRIVERS = {"fake": FakeGitDriver, "real": RealGit}


@pytest.fixture(params=["fake", "real"])
def git(request, base):
    """The same interface over the fake and over real git, rooted at the case's tmp dir."""
    return DRIVERS[request.param](base)


@pytest.fixture
def base(tmp_path):
    return tmp_path.resolve()


@pytest.fixture
def fake_git_driver(base):
    """The fake alone, for cases that run a script in-process and have no real-git twin."""
    return FakeGitDriver(base)


@pytest.fixture
def restored_signal_handlers():
    """A script under test installs signal handlers on the process; put the old ones back."""
    names = (signal.SIGINT, signal.SIGTERM, signal.SIGHUP, signal.SIGPIPE)
    saved = {name: signal.getsignal(name) for name in names}
    yield
    for name, handler in saved.items():
        signal.signal(name, handler)


@pytest.fixture
def git_shim(fake_git_driver):
    """The shim the script runs git through; its `children` lists the processes it started."""
    return GitOnly(fake_git_driver.fake)


@pytest.fixture
def rebase_script_main(git_shim, restored_signal_handlers, monkeypatch):
    """`main` of rebase-and-exec-per-commit, with its git calls answered by the fake_git_driver's fake."""
    script = load_script(REBASE_SCRIPT)
    monkeypatch.setattr(script, "subprocess", git_shim)
    return script.main


@pytest.fixture
def cleanup_script_main(git_shim, restored_signal_handlers, monkeypatch):
    """`main` of cleanup-landed, with its git calls answered by the fake_git_driver's fake."""
    script = load_script(CLEANUP_SCRIPT)
    monkeypatch.setattr(script, "subprocess", git_shim)
    return script.main


def pytest_collection_modifyitems(items):
    check_suspected_flaky(items)
    for item in items:
        if CONTRACT in item.path.parents:
            item.add_marker(pytest.mark.slow)
    # the hook sees the whole session's items, so the path decides
    for item in items:
        if HERE in item.path.parents:
            item.add_marker(pytest.mark.dispatch_scripts)
