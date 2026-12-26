"""These tests run the writer's main against real temporary git repositories."""

import pytest

from work_status.git_repo import fields_of, git
from work_status.script_shim import WRITE_RECORD, load_script

script = load_script(WRITE_RECORD)

COMMON = [
    "title=Feed",
    "mode=dispatcher",
    "session=3f2a9c1e",
    "session pid=4242",
]


def git_repository(root):
    root.mkdir()
    git(root, "init", "-q")
    return root


@pytest.fixture
def project(tmp_path):
    return git_repository(tmp_path.resolve() / "p")


@pytest.fixture
def other_project(tmp_path):
    return git_repository(tmp_path.resolve() / "q")


def write(ledger_dir, fields):
    return script.main([str(ledger_dir), "bs-x", *COMMON, *fields])


def exclude_lines(repository):
    exclude = repository / ".git" / "info" / "exclude"
    return exclude.read_text().splitlines() if exclude.exists() else []


def test_the_records_own_project_and_ignore_line_come_from_the_ledger_dir_while_git_dir_names_another(
    project, other_project, monkeypatch, capsys
):
    ledger_dir = project / ".dispatch" / "bs-x-feed"
    monkeypatch.setenv("GIT_DIR", str(other_project / ".git"))

    got = write(ledger_dir, ["standing=working", "state=running", "step=review round 2"])

    assert got == 0, "expected the write to succeed; stderr: %r" % capsys.readouterr().err
    assert (
        fields_of(ledger_dir / "work-status" / "bs-x"),
        ".dispatch/" in exclude_lines(project),
        ".dispatch/" in exclude_lines(other_project),
    ) == (
        {
            "version": "1",
            "unit": "bs-x",
            "title": "Feed",
            "mode": "dispatcher",
            "project": str(project),
            "session": "3f2a9c1e",
            "session pid": "4242",
            "standing": "working",
            "state": "running",
            "asked": "0",
            "step": "review round 2",
        },
        True,
        False,
    ), "expected the ledger dir's repository as project and as the one ignoring .dispatch/"


def test_a_landed_record_is_checked_against_the_ledger_dirs_repository_while_git_dir_names_another(
    project, other_project, monkeypatch, capsys
):
    git(project, "commit", "-q", "--allow-empty", "-m", "start")
    git(project, "branch", "feed")
    head = git(project, "rev-parse", "HEAD")
    ledger_dir = project / ".dispatch" / "bs-x-feed"
    monkeypatch.setenv("GIT_DIR", str(other_project / ".git"))

    got = write(ledger_dir, ["standing=landed", "state=landed", "main at=%s" % head, "leftover=feed"])

    assert got == 0, "expected the write to succeed; stderr: %r" % capsys.readouterr().err
    assert fields_of(ledger_dir / "work-status" / "bs-x") == {
        "version": "1",
        "unit": "bs-x",
        "title": "Feed",
        "mode": "dispatcher",
        "project": str(project),
        "session": "3f2a9c1e",
        "session pid": "4242",
        "standing": "landed",
        "state": "landed",
        "asked": "0",
        "main at": head,
        "leftover": "feed on main",
    }, "expected main at and the leftover resolved in the ledger dir's repository"
