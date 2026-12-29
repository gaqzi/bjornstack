import pytest

from checks.repos import init
from checks.suite_runs import fmt


@pytest.fixture
def repo(tmp_path, monkeypatch):
    """An empty repository on main, as the current directory."""
    path = tmp_path / "repo"
    path.mkdir()
    monkeypatch.chdir(path)
    init("main")
    return path


@pytest.fixture
def project(repo):
    """A repository whose script/fmt passes; each test adds its suites."""
    fmt()
    return repo
