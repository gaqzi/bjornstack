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


WAIT = [
    "standing=blocked",
    "state=waiting on other work",
    "waiting on=work",
]


def linked_worktree(root, path):
    git(root, "commit", "-q", "--allow-empty", "-m", "start")
    git(root, "worktree", "add", "-q", "-b", path.name, str(path))
    return path


def waits_on_work_record(unit_project, work, work_project):
    return {
        "version": "1",
        "unit": "bs-x",
        "title": "Feed",
        "mode": "dispatcher",
        "project": str(unit_project),
        "session": "3f2a9c1e",
        "session pid": "4242",
        "standing": "blocked",
        "state": "waiting on other work",
        "asked": "0",
        "waiting on": "work",
        "work": work,
        "work project": str(work_project),
        "why": "the new log format reaches main first",
    }


def test_a_work_project_given_as_a_linked_worktree_is_recorded_as_its_main_checkout(
    project, other_project, tmp_path, capsys
):
    worktree = linked_worktree(other_project, tmp_path / "q-wt")
    ledger_dir = project / ".dispatch" / "bs-x-feed"
    wait = ["work=worker-log-format", "work project=%s" % worktree]

    got = write(ledger_dir, WAIT + wait + ["why=the new log format reaches main first"])

    assert got == 0, "expected the write to succeed; stderr: %r" % capsys.readouterr().err
    assert fields_of(ledger_dir / "work-status" / "bs-x") == waits_on_work_record(
        project, "worker-log-format", other_project
    ), "expected work project to be the main checkout of the linked worktree given"


def test_a_wait_with_no_work_project_from_a_linked_worktrees_ledger_names_the_main_checkout(project, capsys):
    worktree = linked_worktree(project, project / ".claude" / "worktrees" / "feed")
    ledger_dir = worktree / ".dispatch" / "bs-x-feed"

    got = write(ledger_dir, WAIT + ["work=bs-y.2", "why=the new log format reaches main first"])

    assert got == 0, "expected the write to succeed; stderr: %r" % capsys.readouterr().err
    assert fields_of(ledger_dir / "work-status" / "bs-x") == waits_on_work_record(
        project, "bs-y.2", project
    ), "expected work project to be the record's own project"


def test_a_work_project_is_recorded_as_given_while_git_dir_names_the_records_project(
    project, other_project, monkeypatch, capsys
):
    ledger_dir = project / ".dispatch" / "bs-x-feed"
    wait = ["work=bs-y.2", "work project=%s" % other_project]
    monkeypatch.setenv("GIT_DIR", str(project / ".git"))

    got = write(ledger_dir, WAIT + wait + ["why=the new log format reaches main first"])

    assert got == 0, "expected the write to succeed; stderr: %r" % capsys.readouterr().err
    assert fields_of(ledger_dir / "work-status" / "bs-x") == waits_on_work_record(
        project, "bs-y.2", other_project
    ), "expected work project to be the repository at the path given, not the one GIT_DIR names"


def a_missing_path_inside_a_repository(tmp_path):
    return git_repository(tmp_path / "there") / "no-such-directory"


def a_directory_in_no_repository(tmp_path):
    path = tmp_path / "not-a-repository"
    path.mkdir()
    return path


NO_MAIN_CHECKOUT = "write-record: work project: no main checkout, its git directory is %r, not .git\n"
NOT_ONE_PLAIN_LINE = "write-record: work project: the main checkout's path must be one plain line, got %r\n"


def a_worktree_of_a_checkout_with_a_newline_in_its_path(tmp_path):
    root = git_repository(tmp_path.resolve() / "n\nwhy: forged reason")
    worktree = linked_worktree(root, tmp_path.resolve() / "n-wt")
    return worktree, NOT_ONE_PLAIN_LINE % str(root)


def a_submodule(tmp_path):
    library = git_repository(tmp_path / "library")
    git(library, "commit", "-q", "--allow-empty", "-m", "start")
    parent = git_repository(tmp_path.resolve() / "parent")
    git(parent, "-c", "protocol.file.allow=always", "submodule", "add", "-q", str(library), "sub")
    return parent / "sub", NO_MAIN_CHECKOUT % str(parent / ".git" / "modules" / "sub")


def a_bare_repository(tmp_path):
    bare = tmp_path.resolve() / "bare.git"
    git(tmp_path, "init", "-q", "--bare", str(bare))
    return bare, NO_MAIN_CHECKOUT % str(bare)


@pytest.fixture
def working_record(project, capsys):
    ledger_dir = project / ".dispatch" / "bs-x-feed"
    got = write(ledger_dir, ["standing=working", "state=running", "step=review round 2"])
    assert got == 0, "setup: expected a working record; stderr: %r" % capsys.readouterr().err
    return ledger_dir / "work-status" / "bs-x"


@pytest.mark.parametrize(
    "work_project",
    [
        a_missing_path_inside_a_repository,
        a_directory_in_no_repository,
    ],
    ids=[
        "a path that does not exist, even inside a repository, is refused",
        "a directory in no git repository is refused",
    ],
)
def test_a_wait_whose_work_project_is_no_path_in_a_repository_is_refused_and_the_record_is_unchanged(
    working_record, tmp_path, capsys, work_project
):
    wait = ["work=bs-y", "work project=%s" % work_project(tmp_path), "why=log first"]
    before = working_record.read_bytes()

    got = write(working_record.parent.parent, WAIT + wait)

    err = capsys.readouterr().err
    assert (
        got,
        len(err.splitlines()),
        err.startswith("write-record: work project:"),
        working_record.read_bytes(),
    ) == (2, 1, True, before), (
        "expected exit 2, one stderr line naming work project and the record unchanged; stderr: %r" % err
    )


@pytest.mark.parametrize(
    "work_project",
    [
        a_worktree_of_a_checkout_with_a_newline_in_its_path,
        a_submodule,
        a_bare_repository,
    ],
    ids=[
        "a worktree whose main checkout's path holds a newline is refused as not one plain line",
        "a submodule is refused as having no main checkout",
        "a bare repository is refused as having no main checkout",
    ],
)
def test_a_wait_whose_work_project_has_no_usable_main_checkout_is_refused_with_the_reason(
    working_record, tmp_path, capsys, work_project
):
    path, refusal = work_project(tmp_path)
    wait = ["work=bs-y", "work project=%s" % path, "why=log first"]
    before = working_record.read_bytes()

    got = write(working_record.parent.parent, WAIT + wait)

    assert (got, capsys.readouterr().err, working_record.read_bytes()) == (2, refusal, before), (
        "expected exit 2, the reason on one stderr line and the record unchanged"
    )


def tree_of(root):
    """Every path under `root` with its content, to show that nothing was written."""
    return {str(path): path.read_bytes() if path.is_file() else None for path in root.rglob("*")}


@pytest.fixture
def checkable(tmp_path, project, monkeypatch):
    """A check with no session file to be found and the current directory in a
    repository, where a write would show."""
    monkeypatch.setenv("HOME", str(tmp_path / "no-home"))
    monkeypatch.chdir(project)


@pytest.fixture
def check_paths(tmp_path, other_project):
    linked = linked_worktree(other_project, tmp_path.resolve() / "q-wt")
    (other_project / "sub").mkdir()
    return {"q": other_project, "linked": linked}


@pytest.mark.parametrize(
    "fields",
    [
        ["work=bs-y.2"],
        ["work=worker-log-format", "work project={q}"],
        ["work=bs-y", "work project={linked}"],
        ["work=bs-y", "work project={q}/sub"],
    ],
    ids=[
        "a work with no work project is accepted",
        "a work with the main checkout of a repository is accepted",
        "a linked worktree is accepted as a work project",
        "a path inside a repository is accepted as a work project",
    ],
)
def test_a_check_of_values_the_writer_accepts_exits_0_silently_and_writes_nothing(
    checkable, check_paths, tmp_path, capsys, fields
):
    arguments = [field.format(**check_paths) for field in fields]
    before = tree_of(tmp_path)

    got = script.main(["--check", *arguments])

    out, err = capsys.readouterr()
    assert (got, out, err, tree_of(tmp_path)) == (0, "", "", before), (
        "expected exit 0, no output and nothing written for %r; stderr: %r" % (fields, err)
    )


def a_work_with_an_edge_space(tmp_path):
    return ["work=bs-y "]


def a_work_project_in_no_repository(tmp_path):
    return ["work=bs-y", "work project=%s" % a_directory_in_no_repository(tmp_path)]


@pytest.mark.parametrize(
    "refused,named",
    [
        (a_work_with_an_edge_space, "work"),
        (a_work_project_in_no_repository, "work project"),
    ],
    ids=[
        "a work with an edge space is refused by the value rules",
        "a work project in no git repository is refused",
    ],
)
def test_a_check_of_values_the_writer_refuses_exits_2_naming_the_field_and_writes_nothing(
    checkable, tmp_path, capsys, refused, named
):
    arguments = refused(tmp_path)
    before = tree_of(tmp_path)

    got = script.main(["--check", *arguments])

    out, err = capsys.readouterr()
    assert (
        got,
        out,
        len(err.splitlines()),
        err.startswith("write-record: %s:" % named),
        tree_of(tmp_path),
    ) == (2, "", 1, True, before), "expected exit 2, one stderr line naming %s and nothing written; stderr: %r" % (
        named,
        err,
    )
