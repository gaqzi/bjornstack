import pytest

from checks.repos import init


@pytest.fixture
def repo(tmp_path, monkeypatch):
    """An empty repository on main, as the current directory."""
    path = tmp_path / "repo"
    path.mkdir()
    monkeypatch.chdir(path)
    init("main")
    return path
