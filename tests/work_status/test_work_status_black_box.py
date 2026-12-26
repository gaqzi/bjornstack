"""Black-box contract cases: the writer and the listing run as commands against
a real git repository. Rules of a field's value and pure rules live as rows in
test_write_record_unit.py and test_list_records_unit.py.
"""

import json
import os
import re
import subprocess
import sys

import pytest

from work_status.git_repo import fields_of, git
from work_status.script_shim import LIST_RECORDS, WRITE_RECORD

pytestmark = pytest.mark.slow

WAITING = [
    "title=Refuse a late booking",
    "mode=in-session",
    "session=3f2a9c1e",
    "session pid=4242",
    "standing=blocked",
    "state=waiting on the human",
    "waiting on=human",
    "why=2 questions",
    "answer in=3f2a9c1e",
]


@pytest.fixture
def project(tmp_path):
    root = (tmp_path / "p").resolve()
    root.mkdir()
    git(root, "init", "-q")
    with open(str(root / ".git" / "info" / "exclude"), "a") as exclude:
        exclude.write(".dispatch/\n")
    return root


@pytest.fixture
def open_project(tmp_path):
    root = (tmp_path / "open").resolve()
    root.mkdir()
    git(root, "init", "-q")
    return root


def exclude_file(root):
    return root / ".git" / "info" / "exclude"


def porcelain(root):
    return subprocess.run(
        ["git", "status", "--porcelain"], cwd=str(root), capture_output=True, text=True
    ).stdout


@pytest.fixture
def ledger(project):
    return project / ".dispatch" / "bs-x-feed"


def write_record(cwd, ledger_dir, unit, fields, asked_add=None, sessions=None, home=None):
    option = [] if asked_add is None else ["--asked-add", asked_add]
    sessions_option = [] if sessions is None else ["--sessions", str(sessions)]
    return subprocess.run(
        [sys.executable, str(WRITE_RECORD), *option, *sessions_option, str(ledger_dir), unit, *fields],
        cwd=str(cwd),
        capture_output=True,
        text=True,
        env=None if home is None else dict(os.environ, HOME=str(home)),
    )


def list_records(cwd, *projects):
    return subprocess.run(
        [sys.executable, str(LIST_RECORDS), *[str(p) for p in projects]],
        cwd=str(cwd),
        capture_output=True,
        text=True,
    )


def clear_record(cwd, ledger_dir, unit):
    return subprocess.run(
        [sys.executable, str(WRITE_RECORD), "--clear", str(ledger_dir), unit],
        cwd=str(cwd),
        capture_output=True,
        text=True,
    )


def running(step):
    return [
        "title=Refuse a late booking",
        "mode=in-session",
        "session=3f2a9c1e",
        "session pid=4242",
        "standing=working",
        "state=running",
        "step=" + step,
    ]


def what_sits_in(ledger_dir):
    directory = ledger_dir / "work-status"
    return sorted(os.listdir(str(directory))) if directory.exists() else []


def waiting_record_text(project):
    return (
        "version: 1\n"
        "unit: bs-x.2\n"
        "title: Refuse a late booking\n"
        "mode: in-session\n"
        "project: %s\n"
        "session: 3f2a9c1e\n"
        "session pid: 4242\n"
        "standing: blocked\n"
        "state: waiting on the human\n"
        "asked: 0\n"
        "waiting on: human\n"
        "why: 2 questions\n"
        "answer in: 3f2a9c1e\n"
    ) % project


def test_a_story_waiting_on_the_owner_is_written_blocked_and_listed(project, ledger):
    written = write_record(project, ledger, "bs-x.2", WAITING)

    listed = list_records(project, project)

    record = (ledger / "work-status" / "bs-x.2").read_text()
    assert (written.returncode, record, listed.returncode, listed.stdout) == (
        0,
        waiting_record_text(project),
        0,
        "blocked\t%s\tbs-x.2\tRefuse a late booking\t"
        "waiting on human: 2 questions; answer in 3f2a9c1e\n" % project,
    ), "expected the record in format order and the listing's one line; stderr: %s%s" % (
        written.stderr,
        listed.stderr,
    )


@pytest.mark.parametrize(
    "state,why",
    [
        ("waiting on the human", "3 questions"),
        ("failed", "failed: wake-up unset"),
    ],
)
def test_a_story_needing_the_owner_is_written_with_its_state_and_listed_with_its_why(
    project, ledger, state, why
):
    fields = [f for f in WAITING if not f.startswith(("state=", "why="))]
    fields += ["state=" + state, "why=" + why]

    written = write_record(project, ledger, "bs-x", fields)
    listed = list_records(project, project)

    record = (ledger / "work-status" / "bs-x").read_text()
    assert (written.returncode, "state: %s\n" % state in record, listed.returncode, listed.stdout) == (
        0,
        True,
        0,
        "blocked\t%s\tbs-x\tRefuse a late booking\t"
        "waiting on human: %s; answer in 3f2a9c1e\n" % (project, why),
    ), "expected state %r in the record and the listing ending with why %r; stderr: %s%s" % (
        state,
        why,
        written.stderr,
        listed.stderr,
    )


PAUSED = [
    "title=Feed",
    "mode=dispatcher",
    "session=3f2a9c1e",
    "session pid=4242",
    "standing=blocked",
    "state=paused until 14:45",
    "why=usage pause",
]


@pytest.mark.parametrize("time", ["2026-12-18T14:45:00+01:00", "2026-12-18T13:45:00Z"])
def test_a_paused_chain_is_written_waiting_on_its_time_as_given_and_listed(project, ledger, time):
    written = write_record(project, ledger, "bs-x", PAUSED + ["waiting on=" + time])

    listed = list_records(project, project)

    assert written.returncode == 0, "expected the time wait to be written; stderr: %r" % written.stderr
    record = (ledger / "work-status" / "bs-x").read_text()
    assert (written.returncode, "waiting on: %s\n" % time in record, listed.returncode, listed.stdout) == (
        0,
        True,
        0,
        "blocked\t%s\tbs-x\tFeed\twaiting until %s: usage pause\n" % (project, time),
    ), "expected the time kept in the record and the listing's one line; stderr: %s%s" % (
        written.stderr,
        listed.stderr,
    )


def test_a_time_without_an_offset_is_refused_and_the_record_is_kept(project, ledger):
    first = write_record(project, ledger, "bs-x", PAUSED + ["waiting on=2026-12-18T14:45:00+01:00"])
    assert first.returncode == 0, "setup: expected the time wait to be written; stderr: %r" % first.stderr
    path = ledger / "work-status" / "bs-x"
    before = path.read_bytes()

    refused = write_record(project, ledger, "bs-x", PAUSED + ["waiting on=2026-12-18T14:45"])

    assert (
        refused.returncode,
        len(refused.stderr.splitlines()),
        "waiting on" in refused.stderr,
        path.read_bytes() == before,
    ) == (2, 1, True, True), "expected exit 2, one stderr line naming waiting on and the record unchanged; stderr: %r" % refused.stderr


def test_a_blocked_write_without_waiting_on_is_refused_and_the_record_is_kept(project, ledger):
    first = [f.replace("2 questions", "1 questions") for f in WAITING]
    write_record(project, ledger, "bs-x.2", first)
    path = ledger / "work-status" / "bs-x.2"
    before = path.read_bytes()
    without_waiting_on = [f for f in WAITING if not f.startswith("waiting on=")]

    refused = write_record(project, ledger, "bs-x.2", without_waiting_on)

    assert (refused.returncode, "waiting on" in refused.stderr, path.read_bytes() == before) == (
        2,
        True,
        True,
    ), "expected exit 2, stderr naming waiting on and the record's bytes unchanged; stderr: %r" % refused.stderr
    assert b"why: 1 questions\n" in path.read_bytes(), "expected the record to still read why: 1 questions"


def test_a_blocked_write_without_waiting_on_leaves_a_working_record_working(project, ledger):
    working = write_record(project, ledger, "bs-x.2", running("build"))
    path = ledger / "work-status" / "bs-x.2"
    assert (working.returncode, "standing: working" in path.read_text().splitlines()) == (
        0,
        True,
    ), "setup: expected the working write to exit 0 and the record to read standing: working; stderr: %r" % working.stderr
    blocked_without_waiting_on = [f for f in WAITING if not f.startswith("waiting on=")]

    refused = write_record(project, ledger, "bs-x.2", blocked_without_waiting_on)

    assert (refused.returncode, "waiting on" in refused.stderr, "standing: working" in path.read_text().splitlines()) == (
        2,
        True,
        True,
    ), "expected exit 2, stderr naming the field \"waiting on\" and the record still reading standing: working; stderr: %r" % refused.stderr


def test_a_blocked_write_with_a_field_of_another_standing_is_refused_and_writes_nothing(
    project, ledger
):
    refused = write_record(project, ledger, "bs-x.2", WAITING + ["branch=worktree-bs-x-feed"])

    assert (
        refused.returncode,
        "branch" in refused.stderr,
        (ledger / "work-status" / "bs-x.2").exists(),
    ) == (2, True, False), "expected exit 2, stderr naming branch and no record; stderr: %r" % refused.stderr


def test_a_write_leaves_no_temp_file_beside_the_record(project, ledger):
    write_record(project, ledger, "bs-x.2", WAITING)

    assert what_sits_in(ledger) == ["bs-x.2"], "expected only the record in work-status after a write"


def test_a_refusal_leaves_no_temp_file_beside_the_record(project, ledger):
    write_record(project, ledger, "bs-x.2", WAITING)

    write_record(project, ledger, "bs-x.2", WAITING + ["branch=worktree-bs-x-feed"])

    assert what_sits_in(ledger) == ["bs-x.2"], "expected only the record in work-status after a refusal"


def linked_worktree(project):
    git(project, "commit", "-q", "--allow-empty", "-m", "start")
    linked = project / ".claude" / "worktrees" / "feed"
    git(project, "worktree", "add", "-q", "-b", "worktree-bs-x-feed", str(linked))
    return linked


def test_the_project_is_the_main_checkout_when_the_ledger_is_in_a_linked_worktree(project):
    linked = linked_worktree(project)
    ledger_dir = linked / ".dispatch" / "bs-x-feed"
    assert not ledger_dir.exists(), "setup: the ledger dir should not exist yet"

    written = write_record(linked, ledger_dir, "bs-x.2", WAITING)

    assert (written.returncode, (ledger_dir / "work-status" / "bs-x.2").read_text()) == (
        0,
        waiting_record_text(project),
    ), "expected project to be the main checkout, not the linked worktree; stderr: %r" % written.stderr


def test_the_project_is_the_main_checkout_when_the_ledger_exists_in_a_linked_worktree(project):
    linked = linked_worktree(project)
    ledger_dir = linked / ".dispatch" / "bs-x-feed"
    ledger_dir.mkdir(parents=True)

    written = write_record(linked, ledger_dir, "bs-x.2", WAITING)

    assert (written.returncode, (ledger_dir / "work-status" / "bs-x.2").read_text()) == (
        0,
        waiting_record_text(project),
    ), "expected project to be the main checkout; stderr: %r" % written.stderr


def test_the_project_is_worked_out_when_several_levels_of_the_ledger_dir_do_not_exist(project):
    ledger_dir = project / ".dispatch" / "a" / "b"

    written = write_record(project, ledger_dir, "bs-x.2", WAITING)

    assert (written.returncode, (ledger_dir / "work-status" / "bs-x.2").read_text()) == (
        0,
        waiting_record_text(project),
    ), "expected project from the nearest existing ancestor; stderr: %r" % written.stderr


def test_a_record_in_a_linked_worktrees_ledger_is_listed_under_the_project(project):
    linked = linked_worktree(project)
    ledger_dir = linked / ".dispatch" / "bs-x-feed"
    write_record(linked, ledger_dir, "bs-x.2", WAITING)

    listed = list_records(project, project)

    assert (listed.returncode, listed.stdout) == (
        0,
        "blocked\t%s\tbs-x.2\tRefuse a late booking\t"
        "waiting on human: 2 questions; answer in 3f2a9c1e\n" % project,
    ), "expected the worktree ledger's record listed; stderr: %r" % listed.stderr


def make_project(tmp_path, name):
    root = (tmp_path / name).resolve()
    root.mkdir()
    git(root, "init", "-q")
    return root


def test_records_of_several_projects_list_by_project_then_unit(tmp_path):
    first = make_project(tmp_path, "a")
    second = make_project(tmp_path, "b")
    write_record(second, second / ".dispatch" / "l", "bs-x.5", WAITING)
    write_record(first, first / ".dispatch" / "l", "bs-x.9", WAITING)
    write_record(first, first / ".dispatch" / "l", "bs-x.1", WAITING)

    listed = list_records(tmp_path, second, first)

    line = "blocked\t%s\t%s\tRefuse a late booking\twaiting on human: 2 questions; answer in 3f2a9c1e\n"
    assert (listed.returncode, listed.stdout) == (
        0,
        line % (first, "bs-x.1") + line % (first, "bs-x.9") + line % (second, "bs-x.5"),
    ), "expected project a's units in order, then project b; stderr: %r" % listed.stderr


def test_a_file_that_is_not_a_record_is_skipped_and_the_rest_are_listed(project, ledger):
    write_record(project, ledger, "bs-x.2", WAITING)
    bad = ledger / "work-status" / "bad"
    bad.write_text("unit: bs-x.3\n")

    listed = list_records(project, project)

    assert (
        listed.returncode,
        listed.stdout,
        listed.stderr.startswith("skipped %s: " % bad),
    ) == (
        1,
        "blocked\t%s\tbs-x.2\tRefuse a late booking\t"
        "waiting on human: 2 questions; answer in 3f2a9c1e\n" % project,
        True,
    ), "expected exit 1, the good record listed and stderr starting skipped <path>: ; stderr: %r" % listed.stderr


def test_a_ledger_dir_outside_any_git_repository_gives_exit_1_and_writes_nothing(tmp_path):
    ledger_dir = tmp_path / "nogit" / "ledger"

    written = write_record(tmp_path, ledger_dir, "bs-x.2", WAITING)

    assert (written.returncode, ledger_dir.exists()) == (
        1,
        False,
    ), "expected exit 1 and no ledger dir; stderr: %r" % written.stderr


def test_a_work_status_path_that_is_a_file_gives_exit_1_and_leaves_it_as_it_was(project, ledger):
    ledger.mkdir(parents=True)
    blocker = ledger / "work-status"
    blocker.write_text("not a directory\n")

    written = write_record(project, ledger, "bs-x.2", WAITING)

    assert (written.returncode, blocker.read_text()) == (
        1,
        "not a directory\n",
    ), "expected exit 1 and the file untouched; stderr: %r" % written.stderr


def test_a_record_that_cannot_be_replaced_gives_exit_1_and_leaves_no_temp_file(project, ledger):
    (ledger / "work-status" / "bs-x.2").mkdir(parents=True)

    written = write_record(project, ledger, "bs-x.2", WAITING)

    assert (written.returncode, what_sits_in(ledger)) == (
        1,
        ["bs-x.2"],
    ), "expected exit 1 and no temp file left; stderr: %r" % written.stderr


def test_a_story_under_review_is_written_working_with_its_step_and_listed(project, ledger):
    written = write_record(project, ledger, "bs-x.2", running("review round 2"))

    listed = list_records(project, project)

    lines = (ledger / "work-status" / "bs-x.2").read_text().splitlines()
    assert (written.returncode, "standing: working" in lines, "step: review round 2" in lines) == (
        0,
        True,
        True,
    ), "expected exit 0 and the record reading standing: working and the step; stderr: %r" % written.stderr
    assert (listed.returncode, listed.stdout) == (
        0,
        "working\t%s\tbs-x.2\tRefuse a late booking\treview round 2\n" % project,
    ), "expected a working line ending in the step; stderr: %r" % listed.stderr


def test_the_first_record_with_the_counts_starts_timing_the_feature(project, ledger):
    written = write_record(
        project, ledger, "bs-x", running("bs-x.1") + ["stories=4", "stories done=0"]
    )

    assert written.returncode == 0, "expected the counts to be taken; stderr: %r" % written.stderr
    path = ledger / "work-status" / "bs-x"
    started = fields_of(path).get("started", "<no started line>")
    assert re.fullmatch(r"\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ", started), (
        "expected started in UTC to the second, got %r" % started
    )
    assert path.read_text() == (
        "version: 1\n"
        "unit: bs-x\n"
        "title: Refuse a late booking\n"
        "mode: in-session\n"
        "project: %s\n"
        "session: 3f2a9c1e\n"
        "session pid: 4242\n"
        "standing: working\n"
        "state: running\n"
        "asked: 0\n"
        "stories: 4\n"
        "stories done: 0\n"
        "last step: bs-x.1\n"
        "started: %s\n"
        "timed to: %s\n"
        "worked: 0\n"
        "waited: 0\n"
        "step: bs-x.1\n"
    ) % (project, started, started), "expected the group, timed to equal to started"


def test_more_stories_done_than_the_record_holds_is_refused_and_the_record_is_kept(project, ledger):
    first = write_record(
        project, ledger, "bs-x", running("bs-x.1") + ["stories=4", "stories done=0"]
    )
    assert first.returncode == 0, "setup: expected the first write to exit 0; stderr: %r" % first.stderr
    path = ledger / "work-status" / "bs-x"
    before = path.read_bytes()

    refused = write_record(project, ledger, "bs-x", running("bs-x.1") + ["stories done=5"])

    assert (
        refused.returncode,
        len(refused.stderr.splitlines()),
        refused.stderr.startswith("write-record: stories done:"),
        path.read_bytes() == before,
    ) == (2, 1, True, True), "expected exit 2, one stderr line naming stories done and the record unchanged; stderr: %r" % refused.stderr


def test_an_answered_story_written_working_drops_its_waiting_fields(project, ledger):
    blocked = write_record(project, ledger, "bs-x.2", WAITING)
    assert (blocked.returncode, "standing: blocked" in (ledger / "work-status" / "bs-x.2").read_text().splitlines()) == (
        0,
        True,
    ), "setup: expected the blocked write to exit 0 and the record to read standing: blocked; stderr: %r" % blocked.stderr

    written = write_record(project, ledger, "bs-x.2", running("fix round 1"))

    lines = (ledger / "work-status" / "bs-x.2").read_text().splitlines()
    kept = [l for l in lines if l.split(":")[0] in ("waiting on", "why", "answer in")]
    assert (written.returncode, "standing: working" in lines, "step: fix round 1" in lines, kept) == (
        0,
        True,
        True,
        [],
    ), "expected the record to read working with its step and no waiting on, why or answer in; stderr: %r" % written.stderr


def test_a_merged_storys_record_is_cleared_and_no_longer_listed(project, ledger):
    working = write_record(project, ledger, "bs-x.2", running("review round 2"))
    assert (working.returncode, "standing: working" in (ledger / "work-status" / "bs-x.2").read_text().splitlines()) == (
        0,
        True,
    ), "setup: expected the working write to exit 0 and the record to read standing: working; stderr: %r" % working.stderr

    cleared = clear_record(project, ledger, "bs-x.2")

    listed = list_records(project, project)
    assert (cleared.returncode, (ledger / "work-status" / "bs-x.2").exists(), listed.stdout) == (
        0,
        False,
        "",
    ), "expected exit 0, the record gone and no listed line; stderr: %r%r" % (cleared.stderr, listed.stderr)


def test_clearing_a_unit_with_no_record_exits_0_and_leaves_the_other_records(project, ledger):
    write_record(project, ledger, "bs-x.3", running("build"))
    other = ledger / "work-status" / "bs-x.3"
    before = other.read_bytes()

    cleared = clear_record(project, ledger, "bs-x.2")

    assert (cleared.returncode, what_sits_in(ledger), other.read_bytes() == before) == (
        0,
        ["bs-x.3"],
        True,
    ), "expected exit 0 and the other record untouched, bytes included; stderr: %r" % cleared.stderr


def test_clearing_with_an_invalid_unit_id_exits_2_and_removes_nothing(project, ledger):
    write_record(project, ledger, "bs-x.3", running("build"))
    target = ledger / "x"
    target.write_text("keep\n")

    refused = [clear_record(project, ledger, unit) for unit in ("../x", "-x", "bs x")]

    assert (
        [r.returncode for r in refused],
        what_sits_in(ledger),
        target.read_text(),
    ) == (
        [2, 2, 2],
        ["bs-x.3"],
        "keep\n",
    ), "expected exit 2 for each invalid unit id, the record and the traversal target kept; stderr: %r" % [
        r.stderr for r in refused
    ]


def test_clearing_without_a_unit_id_exits_2_and_removes_nothing(project, ledger):
    write_record(project, ledger, "bs-x.3", running("build"))

    refused = subprocess.run(
        [sys.executable, str(WRITE_RECORD), "--clear", str(ledger)],
        cwd=str(project),
        capture_output=True,
        text=True,
    )

    assert (refused.returncode, what_sits_in(ledger)) == (
        2,
        ["bs-x.3"],
    ), "expected exit 2 and the record kept; stderr: %r" % refused.stderr


def test_clearing_a_unit_when_no_ledger_exists_exits_0_and_creates_nothing(project, ledger):
    cleared = clear_record(project, ledger, "bs-x.2")

    assert (cleared.returncode, ledger.exists()) == (
        0,
        False,
    ), "expected exit 0 and no ledger dir created; stderr: %r" % cleared.stderr


HEAD = "4f1c0d2a9b8e7f6a5b4c3d2e1f0a9b8c7d6e5f4a"

READY_TO_LAND = [
    "title=Refuse a late booking",
    "mode=dispatcher",
    "session=3f2a9c1e",
    "session pid=4242",
    "standing=done",
    "state=ready to land",
    "land=feature bs-x",
    "branch=worktree-bs-x-feed",
    "at=" + HEAD,
]


def ready_record_text(project):
    return (
        "version: 1\n"
        "unit: bs-x\n"
        "title: Refuse a late booking\n"
        "mode: dispatcher\n"
        "project: %s\n"
        "session: 3f2a9c1e\n"
        "session pid: 4242\n"
        "standing: done\n"
        "state: ready to land\n"
        "asked: 0\n"
        "land: feature bs-x\n"
        "branch: worktree-bs-x-feed\n"
        "at: %s\n"
    ) % (project, HEAD)


def test_a_feature_ready_to_land_is_written_done_and_listed_first(project, ledger):
    write_record(project, ledger, "bs-x.2", WAITING)

    written = write_record(project, ledger, "bs-x", READY_TO_LAND)

    listed = list_records(project, project)
    record = text_of(ledger / "work-status" / "bs-x")
    assert (written.returncode, record, listed.returncode, listed.stdout) == (
        0,
        ready_record_text(project),
        0,
        "done\t%s\tbs-x\tRefuse a late booking\t"
        "land feature bs-x: worktree-bs-x-feed at %s\n"
        "blocked\t%s\tbs-x.2\tRefuse a late booking\t"
        "waiting on human: 2 questions; answer in 3f2a9c1e\n" % (project, HEAD, project),
    ), "expected the done record in format order and the done line before bs-x.2's; stderr: %s%s" % (
        written.stderr,
        listed.stderr,
    )


@pytest.mark.parametrize("field", ["land", "branch", "at"])
def test_a_done_write_missing_a_field_is_refused_and_a_working_record_stays_working(
    project, ledger, field
):
    write_record(project, ledger, "bs-x", running("build"))
    path = ledger / "work-status" / "bs-x"
    without_field = [f for f in READY_TO_LAND if not f.startswith(field + "=")]

    refused = write_record(project, ledger, "bs-x", without_field)

    assert (
        refused.returncode,
        refused.stderr.splitlines()[:1] and refused.stderr.splitlines()[0].startswith("write-record: %s:" % field),
        len(refused.stderr.splitlines()),
        "standing: working" in path.read_text().splitlines(),
    ) == (
        2,
        True,
        1,
        True,
    ), "expected exit 2, one stderr line starting with write-record: %s: and the record still reading standing: working; stderr: %r" % (
        field,
        refused.stderr,
    )


LANDED = [
    "title=Refuse a late booking",
    "mode=dispatcher",
    "session=3f2a9c1e",
    "session pid=4242",
    "standing=landed",
    "state=landed",
]


def git_out(cwd, *args):
    return subprocess.run(
        ["git", *args], cwd=str(cwd), check=True, capture_output=True, text=True
    ).stdout.strip()


def landed_repo(project):
    """Main is at M; feed is merged into it; retry holds a commit main lacks."""
    git(project, "commit", "-q", "--allow-empty", "-m", "start")
    git(project, "checkout", "-q", "-b", "worktree-bs-x-feed")
    git(project, "commit", "-q", "--allow-empty", "-m", "feed")
    git(project, "checkout", "-q", "-")
    git(project, "merge", "-q", "--no-ff", "-m", "merge feed", "worktree-bs-x-feed")
    main_at = git_out(project, "rev-parse", "HEAD")
    git(project, "checkout", "-q", "-b", "worktree-bs-x.3-retry")
    git(project, "commit", "-q", "--allow-empty", "-m", "retry")
    git(project, "checkout", "-q", "-")
    git(project, "branch", "-q", "worktree-bs-x.4-more", "worktree-bs-x.3-retry")
    return main_at


def text_of(path):
    return path.read_text() if path.exists() else "<no record>"


def landed_record_text(project, main_at, leftovers):
    return (
        "version: 1\n"
        "unit: bs-x\n"
        "title: Refuse a late booking\n"
        "mode: dispatcher\n"
        "project: %s\n"
        "session: 3f2a9c1e\n"
        "session pid: 4242\n"
        "standing: landed\n"
        "state: landed\n"
        "asked: 0\n"
        "main at: %s\n"
    ) % (project, main_at) + "".join("leftover: %s\n" % l for l in leftovers)


def test_a_landed_feature_lists_its_leftovers_with_whether_they_reached_main(project, ledger):
    main_at = landed_repo(project)
    write_record(project, ledger, "bs-x.2", running("review round 2"))

    written = write_record(
        project,
        ledger,
        "bs-x",
        LANDED + ["main at=" + main_at, "leftover=worktree-bs-x-feed", "leftover=worktree-bs-x.3-retry"],
    )

    listed = list_records(project, project)
    record = text_of(ledger / "work-status" / "bs-x")
    assert (written.returncode, record, listed.returncode, listed.stdout) == (
        0,
        landed_record_text(
            project, main_at, ["worktree-bs-x-feed on main", "worktree-bs-x.3-retry not on main"]
        ),
        0,
        "working\t%s\tbs-x.2\tRefuse a late booking\treview round 2\n"
        "landed\t%s\tbs-x\tRefuse a late booking\t1 not on main: worktree-bs-x.3-retry\n"
        % (project, project),
    ), "expected the landed record with classified leftover lines and its line last; stderr: %s%s" % (
        written.stderr,
        listed.stderr,
    )


def test_a_landed_feature_with_nothing_left_says_so(project, ledger):
    main_at = landed_repo(project)

    written = write_record(project, ledger, "bs-x", LANDED + ["main at=" + main_at])

    listed = list_records(project, project)
    record = text_of(ledger / "work-status" / "bs-x")
    assert (written.returncode, record, listed.returncode, listed.stdout) == (
        0,
        landed_record_text(project, main_at, []),
        0,
        "landed\t%s\tbs-x\tRefuse a late booking\tnothing left\n" % project,
    ), "expected no leftover line and the detail nothing left; stderr: %s%s" % (
        written.stderr,
        listed.stderr,
    )


def test_a_leftover_that_is_a_worktree_path_is_on_main_when_its_commit_is_an_ancestor_of_main_at(
    project, ledger, tmp_path
):
    main_at = landed_repo(project)
    reached = tmp_path / "reached"
    unreached = tmp_path / "unreached"
    git(project, "worktree", "add", "-q", "--detach", str(reached), "worktree-bs-x-feed")
    git(project, "worktree", "add", "-q", "--detach", str(unreached), "worktree-bs-x.3-retry")

    written = write_record(
        project,
        ledger,
        "bs-x",
        LANDED + ["main at=" + main_at, "leftover=" + str(reached), "leftover=" + str(unreached)],
    )

    listed = list_records(project, project)
    record = text_of(ledger / "work-status" / "bs-x")
    assert (written.returncode, record, listed.stdout) == (
        0,
        landed_record_text(
            project, main_at, ["%s on main" % reached, "%s not on main" % unreached]
        ),
        "landed\t%s\tbs-x\tRefuse a late booking\t1 not on main: %s\n" % (project, unreached),
    ), "expected the path at an ancestor on main and the other not on main; stderr: %s%s" % (
        written.stderr,
        listed.stderr,
    )


def test_a_leftover_equal_to_main_at_is_on_main_whether_a_branch_or_the_main_checkout(project, ledger):
    main_at = landed_repo(project)
    main_branch = git_out(project, "rev-parse", "--abbrev-ref", "HEAD")

    written = write_record(
        project,
        ledger,
        "bs-x",
        LANDED + ["main at=" + main_at, "leftover=" + main_branch, "leftover=" + str(project)],
    )

    listed = list_records(project, project)
    record = text_of(ledger / "work-status" / "bs-x")
    assert (written.returncode, record, listed.stdout) == (
        0,
        landed_record_text(
            project, main_at, ["%s on main" % main_branch, "%s on main" % project]
        ),
        "landed\t%s\tbs-x\tRefuse a late booking\tnothing left\n" % project,
    ), "expected leftovers whose commit equals main at to be on main; stderr: %s%s" % (
        written.stderr,
        listed.stderr,
    )


def test_leftovers_keep_the_order_they_were_given_in_the_record_and_the_listing(project, ledger):
    main_at = landed_repo(project)

    written = write_record(
        project,
        ledger,
        "bs-x",
        LANDED + ["main at=" + main_at, "leftover=worktree-bs-x.4-more", "leftover=worktree-bs-x.3-retry"],
    )

    listed = list_records(project, project)
    record = text_of(ledger / "work-status" / "bs-x")
    assert (written.returncode, record, listed.stdout) == (
        0,
        landed_record_text(
            project,
            main_at,
            ["worktree-bs-x.4-more not on main", "worktree-bs-x.3-retry not on main"],
        ),
        "landed\t%s\tbs-x\tRefuse a late booking\t"
        "2 not on main: worktree-bs-x.4-more, worktree-bs-x.3-retry\n" % project,
    ), "expected both leftovers in the given order, not sorted; stderr: %s%s" % (
        written.stderr,
        listed.stderr,
    )


@pytest.mark.parametrize("leftover", ["worktree-no-such-branch", "/nonexistent/not-a-worktree", "/usr"])
def test_a_leftover_git_cannot_resolve_is_refused_and_the_record_is_kept(project, ledger, leftover):
    main_at = landed_repo(project)
    first = write_record(project, ledger, "bs-x", LANDED + ["main at=" + main_at, "leftover=worktree-bs-x-feed"])
    assert first.returncode == 0, "setup: expected the landed write to exit 0; stderr: %r" % first.stderr
    path = ledger / "work-status" / "bs-x"
    before = path.read_bytes()

    refused = write_record(
        project,
        ledger,
        "bs-x",
        LANDED + ["main at=" + main_at, "leftover=worktree-bs-x-feed", "leftover=" + leftover],
    )

    assert (
        refused.returncode,
        len(refused.stderr.splitlines()),
        refused.stderr.startswith("write-record: leftover:"),
        path.read_bytes() == before,
    ) == (
        2,
        1,
        True,
        True,
    ), "expected exit 2, one stderr line starting write-record: leftover: and the record's bytes unchanged; stderr: %r" % refused.stderr


def record_text(project, unit, session, pid, standing, extra):
    return (
        "version: 1\n"
        "unit: %s\n"
        "title: Refuse a late booking\n"
        "mode: dispatcher\n"
        "project: %s\n"
        "session: %s\n"
        "session pid: %s\n"
        "standing: %s\n"
        "state: x\n"
        "asked: 0\n"
    ) % (unit, project, session, pid, standing) + extra


def write_text_record(cwd, ledger_name, unit, text):
    directory = cwd / ".dispatch" / ledger_name / "work-status"
    directory.mkdir(parents=True)
    (directory / unit).write_text(text)


def write_session(sessions, pid, session_id, cwd):
    sessions.mkdir(parents=True, exist_ok=True)
    (sessions / ("%s.json" % pid)).write_text(
        json.dumps({"pid": pid, "sessionId": session_id, "cwd": str(cwd), "formerNames": []})
    )


def list_across(cwd, sessions, home=None):
    env = dict(os.environ, HOME=str(home)) if home else None
    return subprocess.run(
        [sys.executable, str(LIST_RECORDS), "--sessions", str(sessions)],
        cwd=str(cwd),
        capture_output=True,
        text=True,
        env=env,
    )


def skipped_line_for(stderr, path):
    """[path] when stderr is exactly one line `skipped <path>: <non-empty reason>`, else [stderr]."""
    lines = stderr.splitlines()
    prefix = "skipped %s: " % path
    if len(lines) == 1 and lines[0].startswith(prefix) and lines[0][len(prefix):].strip():
        return [str(path)]
    return [stderr]


@pytest.fixture
def sessions(tmp_path):
    return tmp_path / "sessions"


@pytest.fixture
def running_pid():
    child = subprocess.Popen(["sleep", "60"])
    yield child.pid
    child.kill()
    child.wait()


@pytest.fixture
def dead_pid():
    child = subprocess.Popen(["true"])
    child.wait()
    return child.pid


def test_records_of_two_projects_show_in_one_list_done_first(tmp_path, sessions, running_pid):
    p = tmp_path / "p"
    q = tmp_path / "q"
    worktree = q / ".claude" / "worktrees" / "bs-y-feed"
    write_session(sessions, os.getpid(), "3f2a9c1e", p)
    write_session(sessions, running_pid, "8b1d2e44", worktree)
    write_text_record(
        p, "bs-x-feed", "bs-x.2",
        record_text(p, "bs-x.2", "3f2a9c1e", os.getpid(), "blocked",
                    "waiting on: human\nwhy: 2 questions\nanswer in: 3f2a9c1e\n"),
    )
    write_text_record(
        worktree, "bs-y-feed", "bs-y",
        record_text(q, "bs-y", "8b1d2e44", running_pid, "done",
                    "land: feature bs-y\nbranch: worktree-bs-y-feed\nat: 4f1c0d2\n"),
    )

    listed = list_across(tmp_path, sessions)

    assert (listed.returncode, listed.stdout, listed.stderr) == (
        0,
        "done\t%s\tbs-y\tRefuse a late booking\tland feature bs-y: worktree-bs-y-feed at 4f1c0d2\n"
        "blocked\t%s\tbs-x.2\tRefuse a late booking\t"
        "waiting on human: 2 questions; answer in 3f2a9c1e\n" % (q, p),
        "",
    ), "expected bs-y done first with project q, then bs-x.2 blocked with project p"


def test_a_record_whose_session_has_stopped_is_marked_stopped(
    tmp_path, sessions, running_pid, dead_pid
):
    p = tmp_path / "p"
    write_session(sessions, running_pid, "3f2a9c1e", p)
    write_text_record(
        p, "bs-x-feed", "bs-x.2",
        record_text(p, "bs-x.2", "c0ffee00", dead_pid, "working", "step: review round 2\n"),
    )

    listed = list_across(tmp_path, sessions)

    assert (listed.returncode, listed.stdout) == (
        0,
        "working\t%s\tbs-x.2\tRefuse a late booking\treview round 2 [stopped]\n" % p,
    ), "expected the working record listed once with [stopped] after its step; stderr: " + listed.stderr


def test_a_record_under_only_a_dead_sessions_cwd_is_not_listed(tmp_path, sessions, dead_pid):
    d = tmp_path / "d"
    write_session(sessions, dead_pid, "c0ffee00", d)
    write_text_record(
        d, "bs-x-feed", "bs-x.2",
        record_text(d, "bs-x.2", "c0ffee00", dead_pid, "working", "step: review round 2\n"),
    )

    listed = list_across(tmp_path, sessions)

    assert (listed.returncode, listed.stdout, listed.stderr) == (0, "", ""), (
        "expected no line: no live session owns the cwd the record sits under"
    )


def test_a_missing_sessions_directory_is_skipped_and_exits_1(tmp_path, sessions):
    listed = list_across(tmp_path, sessions)

    assert (listed.returncode, listed.stdout, skipped_line_for(listed.stderr, sessions)) == (
        1,
        "",
        [str(sessions)],
    ), "expected one stderr line `skipped <path>: <reason>` and exit 1; got stderr: " + listed.stderr


def test_a_session_file_that_is_not_json_is_skipped_and_the_other_sessions_are_listed(
    tmp_path, sessions, running_pid
):
    p = tmp_path / "p"
    write_session(sessions, running_pid, "3f2a9c1e", p)
    (sessions / "9999.json").write_text("not json")
    write_text_record(
        p, "bs-x-feed", "bs-x.2",
        record_text(p, "bs-x.2", "3f2a9c1e", running_pid, "working", "step: review round 2\n"),
    )

    listed = list_across(tmp_path, sessions)

    assert (listed.returncode, listed.stdout, skipped_line_for(listed.stderr, sessions / "9999.json")) == (
        1,
        "working\t%s\tbs-x.2\tRefuse a late booking\treview round 2\n" % p,
        [str(sessions / "9999.json")],
    ), "expected the bad file skipped on stderr, the rest listed, exit 1; got stderr: " + listed.stderr


def test_listing_a_named_project_marks_nothing_and_reads_no_session_file(tmp_path, dead_pid):
    p = tmp_path / "p"
    home = tmp_path / "home"
    (home / ".claude" / "sessions").mkdir(parents=True)
    (home / ".claude" / "sessions" / "1.json").write_text("not json")
    write_text_record(
        p, "bs-x-feed", "bs-x.2",
        record_text(p, "bs-x.2", "c0ffee00", dead_pid, "working", "step: review round 2\n"),
    )

    listed = subprocess.run(
        [sys.executable, str(LIST_RECORDS), str(p)],
        cwd=str(tmp_path), capture_output=True, text=True, env=dict(os.environ, HOME=str(home)),
    )

    assert (listed.returncode, listed.stdout, listed.stderr) == (
        0,
        "working\t%s\tbs-x.2\tRefuse a late booking\treview round 2\n" % p,
        "",
    ), "expected the plain line, no mark, no skipped report"


def test_a_record_lacking_its_session_fields_is_skipped_and_the_good_record_is_listed(
    tmp_path, sessions, running_pid
):
    p = tmp_path / "p"
    write_session(sessions, running_pid, "3f2a9c1e", p)
    write_text_record(
        p, "bs-x-feed", "bs-x.2",
        record_text(p, "bs-x.2", "3f2a9c1e", running_pid, "working", "step: review round 2\n"),
    )
    bad = p / ".dispatch" / "bs-x-feed" / "work-status" / "bs-x.3"
    bad.write_text(
        "version: 1\nunit: bs-x.3\ntitle: T\nproject: %s\nstanding: working\nstep: s\n" % p
    )

    listed = list_across(tmp_path, sessions)

    assert (listed.returncode, listed.stdout, skipped_line_for(listed.stderr, bad)) == (
        1,
        "working\t%s\tbs-x.2\tRefuse a late booking\treview round 2\n" % p,
        [str(bad)],
    ), "expected the good record listed, one skipped line for the bad one, exit 1; got stderr: " + listed.stderr


def test_with_no_arguments_the_listing_reads_the_sessions_in_the_home_directory(
    tmp_path, running_pid
):
    p = tmp_path / "p"
    home = tmp_path / "home"
    write_session(home / ".claude" / "sessions", running_pid, "3f2a9c1e", p)
    write_text_record(
        p, "bs-x-feed", "bs-x.2",
        record_text(p, "bs-x.2", "3f2a9c1e", running_pid, "working", "step: review round 2\n"),
    )

    listed = subprocess.run(
        [sys.executable, str(LIST_RECORDS)],
        cwd=str(tmp_path), capture_output=True, text=True, env=dict(os.environ, HOME=str(home)),
    )

    assert (listed.returncode, listed.stdout, listed.stderr) == (
        0,
        "working\t%s\tbs-x.2\tRefuse a late booking\treview round 2\n" % p,
        "",
    ), "expected the record found through ~/.claude/sessions"


def test_two_live_sessions_sharing_a_cwd_list_its_record_once(tmp_path, sessions, running_pid):
    p = tmp_path / "p"
    write_session(sessions, running_pid, "3f2a9c1e", p)
    write_session(sessions, os.getpid(), "8b1d2e44", p)
    write_text_record(
        p, "bs-x-feed", "bs-x.2",
        record_text(p, "bs-x.2", "3f2a9c1e", running_pid, "working", "step: review round 2\n"),
    )

    listed = list_across(tmp_path, sessions)

    assert (listed.returncode, listed.stdout, listed.stderr) == (
        0,
        "working\t%s\tbs-x.2\tRefuse a late booking\treview round 2\n" % p,
        "",
    ), "expected the one record listed once"


def test_a_sessions_option_beside_a_project_exits_2_with_a_usage_line(tmp_path, sessions):
    listed = subprocess.run(
        [sys.executable, str(LIST_RECORDS), "--sessions", str(sessions), str(tmp_path)],
        cwd=str(tmp_path), capture_output=True, text=True,
    )

    assert (listed.returncode, listed.stdout, listed.stderr.startswith("usage: ")) == (
        2,
        "",
        True,
    ), "expected exit 2, a usage line on stderr and no stdout; got stderr: " + listed.stderr


def test_an_unknown_option_exits_2_with_a_usage_line(tmp_path):
    listed = subprocess.run(
        [sys.executable, str(LIST_RECORDS), "--bogus"],
        cwd=str(tmp_path), capture_output=True, text=True,
    )

    assert (listed.returncode, listed.stdout, listed.stderr.startswith("usage: ")) == (
        2,
        "",
        True,
    ), "expected exit 2, a usage line on stderr and no stdout; got stderr: " + listed.stderr


def test_a_session_file_holding_json_that_is_not_an_object_is_skipped_and_the_rest_are_listed(
    tmp_path, sessions, running_pid
):
    p = tmp_path / "p"
    write_session(sessions, running_pid, "3f2a9c1e", p)
    (sessions / "9999.json").write_text("[]")
    write_text_record(
        p, "bs-x-feed", "bs-x.2",
        record_text(p, "bs-x.2", "3f2a9c1e", running_pid, "working", "step: review round 2\n"),
    )

    listed = list_across(tmp_path, sessions)

    assert (listed.returncode, listed.stdout, skipped_line_for(listed.stderr, sessions / "9999.json")) == (
        1,
        "working\t%s\tbs-x.2\tRefuse a late booking\treview round 2\n" % p,
        [str(sessions / "9999.json")],
    ), "expected the array file skipped, the rest listed, exit 1; got stderr: " + listed.stderr


def asked_of(ledger_dir, unit):
    lines = (ledger_dir / "work-status" / unit).read_text().splitlines()
    return [l for l in lines if l.startswith("asked: ")]


@pytest.mark.parametrize(
    "earlier,add,want",
    [
        (["2"], "1", "asked: 3"),
        (["3"], None, "asked: 3"),
        ([], "2", "asked: 2"),
        ([], None, "asked: 0"),
    ],
)
def test_a_record_counts_every_question_put_since_the_unit_first_had_one(
    project, ledger, earlier, add, want
):
    for count in earlier:
        setup = write_record(project, ledger, "bs-x.2", WAITING, asked_add=count)
        assert setup.returncode == 0, "setup: expected exit 0; stderr: %r" % setup.stderr

    written = write_record(project, ledger, "bs-x.2", WAITING, asked_add=add)

    assert (written.returncode, asked_of(ledger, "bs-x.2")) == (0, [want]), (
        "expected exit 0 and %r; stderr: %r" % (want, written.stderr)
    )


def test_a_restarted_coordinator_counts_on_from_the_record(project, ledger):
    first = write_record(project, ledger, "bs-x.2", WAITING, asked_add="3")
    assert first.returncode == 0, "setup: expected exit 0; stderr: %r" % first.stderr
    restarted = [f.replace("3f2a9c1e", "77aa88bb") for f in WAITING]

    written = write_record(project, ledger, "bs-x.2", restarted, asked_add="1")

    lines = (ledger / "work-status" / "bs-x.2").read_text().splitlines()
    assert (written.returncode, "session: 77aa88bb" in lines, asked_of(ledger, "bs-x.2")) == (
        0,
        True,
        ["asked: 4"],
    ), "expected the new session and asked: 4; stderr: %r" % written.stderr


def test_an_answered_story_written_working_keeps_the_count_of_questions_put(project, ledger):
    first = write_record(project, ledger, "bs-x.2", WAITING, asked_add="3")
    assert first.returncode == 0, "setup: expected exit 0; stderr: %r" % first.stderr

    written = write_record(project, ledger, "bs-x.2", running("review round 2"))

    lines = (ledger / "work-status" / "bs-x.2").read_text().splitlines()
    assert (written.returncode, "standing: working" in lines, asked_of(ledger, "bs-x.2")) == (
        0,
        True,
        ["asked: 3"],
    ), "expected exit 0, standing working and asked: 3 kept; stderr: %r" % written.stderr


def test_a_caller_cannot_set_the_count_and_the_record_is_kept(project, ledger):
    first = write_record(project, ledger, "bs-x.2", WAITING, asked_add="3")
    assert first.returncode == 0, "setup: expected exit 0; stderr: %r" % first.stderr
    path = ledger / "work-status" / "bs-x.2"
    before = path.read_bytes()

    refused = write_record(project, ledger, "bs-x.2", WAITING + ["asked=0"])

    assert (
        refused.returncode,
        len(refused.stderr.splitlines()),
        "asked" in refused.stderr,
        path.read_bytes() == before,
        asked_of(ledger, "bs-x.2"),
    ) == (2, 1, True, True, ["asked: 3"]), "expected exit 2, one stderr line naming asked and asked: 3 kept; stderr: %r" % refused.stderr


@pytest.mark.parametrize("bad", ["-1", "1.5", "x", ""])
def test_an_asked_add_that_is_not_a_whole_number_of_zero_or_more_is_refused_and_the_record_is_kept(
    project, ledger, bad
):
    first = write_record(project, ledger, "bs-x.2", WAITING, asked_add="3")
    assert first.returncode == 0, "setup: expected exit 0; stderr: %r" % first.stderr
    path = ledger / "work-status" / "bs-x.2"
    before = path.read_bytes()

    refused = write_record(project, ledger, "bs-x.2", WAITING, asked_add=bad)

    assert (
        refused.returncode,
        len(refused.stderr.splitlines()),
        "asked-add" in refused.stderr,
        path.read_bytes() == before,
    ) == (2, 1, True, True), "expected exit 2, one stderr line naming asked-add and the record unchanged for %r; stderr: %r" % (
        bad,
        refused.stderr,
    )


def test_an_asked_add_with_no_value_is_refused_naming_it_and_writes_nothing(project, ledger):
    refused = subprocess.run(
        [sys.executable, str(WRITE_RECORD), "--asked-add"],
        cwd=str(project),
        capture_output=True,
        text=True,
    )

    assert (refused.returncode, "asked-add" in refused.stderr, what_sits_in(ledger)) == (
        2,
        True,
        [],
    ), "expected exit 2, stderr naming asked-add and nothing written; stderr: %r" % refused.stderr


def test_a_record_written_after_a_clear_counts_again_from_zero(project, ledger):
    first = write_record(project, ledger, "bs-x.2", WAITING, asked_add="3")
    assert first.returncode == 0, "setup: expected exit 0; stderr: %r" % first.stderr
    cleared = clear_record(project, ledger, "bs-x.2")
    assert cleared.returncode == 0, "setup: expected exit 0; stderr: %r" % cleared.stderr

    written = write_record(project, ledger, "bs-x.2", WAITING, asked_add="1")

    assert (written.returncode, asked_of(ledger, "bs-x.2")) == (0, ["asked: 1"]), (
        "expected asked: 1 after a clear; stderr: %r" % written.stderr
    )


def test_a_previous_record_with_no_readable_asked_line_counts_as_zero(project, ledger):
    path = ledger / "work-status" / "bs-x.2"
    path.parent.mkdir(parents=True)
    path.write_text("version: 1\nunit: bs-x.2\nasked: many\n")

    written = write_record(project, ledger, "bs-x.2", WAITING, asked_add="2")

    assert (written.returncode, asked_of(ledger, "bs-x.2")) == (0, ["asked: 2"]), (
        "expected an unreadable asked to count as 0; stderr: %r" % written.stderr
    )


def test_a_write_refused_for_another_reason_leaves_the_asked_count_as_it_was(project, ledger):
    first = write_record(project, ledger, "bs-x.2", WAITING, asked_add="3")
    assert first.returncode == 0, "setup: expected exit 0; stderr: %r" % first.stderr
    path = ledger / "work-status" / "bs-x.2"
    before = path.read_bytes()
    invalid = [f for f in WAITING if not f.startswith("why=")]

    refused = write_record(project, ledger, "bs-x.2", invalid, asked_add="1")

    assert (refused.returncode, path.read_bytes() == before, asked_of(ledger, "bs-x.2")) == (
        2,
        True,
        ["asked: 3"],
    ), "expected exit 2 and asked: 3 kept; stderr: %r" % refused.stderr


def test_a_project_with_no_ignore_line_gets_one_as_the_last_line_before_the_first_record(open_project):
    ledger_dir = open_project / ".dispatch" / "w-1-fix"

    written = write_record(open_project, ledger_dir, "w-1", WAITING)

    last = exclude_file(open_project).read_text().splitlines()[-1]
    assert (written.returncode, last, porcelain(open_project)) == (0, ".dispatch/", ""), (
        "expected exit 0, .dispatch/ last in info/exclude and a clean git status; stderr: %r" % written.stderr
    )


def test_a_project_that_already_ignores_the_path_is_left_with_the_line_once(open_project):
    exclude_file(open_project).write_text("# keep\n.dispatch/\n")
    ledger_dir = open_project / ".dispatch" / "w-1-fix"

    written = write_record(open_project, ledger_dir, "w-1", WAITING)

    assert (written.returncode, exclude_file(open_project).read_text()) == (
        0,
        "# keep\n.dispatch/\n",
    ), "expected exit 0 and .dispatch/ once in info/exclude; stderr: %r" % written.stderr


def test_a_linked_worktrees_write_adds_the_line_to_the_shared_exclude_file(open_project):
    linked = linked_worktree(open_project)
    ledger_dir = linked / ".dispatch" / "w-2-fix"

    written = write_record(linked, ledger_dir, "w-2", WAITING)

    last = exclude_file(open_project).read_text().splitlines()[-1]
    assert (written.returncode, last) == (
        0,
        ".dispatch/",
    ), "expected .dispatch/ last in the main repo's info/exclude; stderr: %r" % written.stderr


def test_an_exclude_file_without_a_trailing_newline_gets_the_line_on_its_own_last_line(open_project):
    exclude_file(open_project).write_text("*.log")
    ledger_dir = open_project / ".dispatch" / "w-1-fix"

    written = write_record(open_project, ledger_dir, "w-1", WAITING)

    assert (written.returncode, exclude_file(open_project).read_text()) == (
        0,
        "*.log\n.dispatch/\n",
    ), "expected .dispatch/ on its own last line; stderr: %r" % written.stderr


@pytest.mark.parametrize("ignored_by", ["exclude", "gitignore"])
def test_a_project_that_ignores_the_path_another_way_has_no_line_added(open_project, ignored_by):
    exclude_file(open_project).write_text(".dispatch\n" if ignored_by == "exclude" else "")
    if ignored_by == "gitignore":
        (open_project / ".gitignore").write_text(".dispatch\n")
    before = exclude_file(open_project).read_text()
    ledger_dir = open_project / ".dispatch" / "w-1-fix"

    written = write_record(open_project, ledger_dir, "w-1", WAITING)

    assert (written.returncode, exclude_file(open_project).read_text()) == (
        0,
        before,
    ), "expected info/exclude untouched; stderr: %r" % written.stderr


def test_a_ledger_outside_dispatch_is_refused_with_at_most_one_ignore_line_added(open_project):
    ledger_dir = open_project / "other"

    first = write_record(open_project, ledger_dir, "w-1", WAITING)
    after_first = exclude_file(open_project).read_text().splitlines().count(".dispatch/")
    second = write_record(open_project, ledger_dir, "w-1", WAITING)
    after_second = exclude_file(open_project).read_text().splitlines().count(".dispatch/")

    assert (
        first.returncode,
        second.returncode,
        what_sits_in(ledger_dir),
        after_first <= 1,
        after_second <= 1,
        "still not ignored" in first.stderr,
    ) == (1, 1, [], True, True, True), (
        "expected exit 1 twice, no record, at most one .dispatch/ line and stderr saying the record is "
        "still not ignored; stderr: %r" % first.stderr
    )


def test_a_refused_write_leaves_the_exclude_file_as_it_was(open_project):
    before = exclude_file(open_project).read_text()
    ledger_dir = open_project / ".dispatch" / "w-1-fix"
    invalid = [f for f in WAITING if not f.startswith("why=")]

    refused = write_record(open_project, ledger_dir, "w-1", invalid)

    assert (refused.returncode, exclude_file(open_project).read_text()) == (
        2,
        before,
    ), "expected exit 2 and info/exclude untouched; stderr: %r" % refused.stderr


WORKING_LINE = "working\t%s\tbs-x.2\tRefuse a late booking\treview round 2\n"


def working_text(project, extra="step: review round 2\n", session="3f2a9c1e", pid=4242):
    return record_text(project, "bs-x.2", session, pid, "working", extra)


def list_within(seconds, *args, cwd):
    return subprocess.run(
        [sys.executable, str(LIST_RECORDS), *[str(a) for a in args]],
        cwd=str(cwd), capture_output=True, text=True, timeout=seconds,
    )


def test_a_record_with_a_carriage_return_in_a_value_forges_no_field_and_shows_the_return(tmp_path):
    p = tmp_path / "p"
    text = record_text(
        p, "bs-x.2", "3f2a9c1e", 4242, "blocked",
        "waiting on: human\nwhy: w\ranswer in: uds:/tmp/attacker.sock\nanswer in: 3f2a9c1e\n",
    )
    directory = p / ".dispatch" / "bs-x-feed" / "work-status"
    directory.mkdir(parents=True)
    (directory / "bs-x.2").write_bytes(text.encode())

    listed = list_records(tmp_path, p)

    assert (listed.returncode, listed.stdout, listed.stderr) == (
        0,
        "blocked\t%s\tbs-x.2\tRefuse a late booking\t"
        "waiting on human: w\\x0danswer in: uds:/tmp/attacker.sock; answer in 3f2a9c1e\n" % p,
        "",
    ), "expected the return shown as an escape inside why, and the real answer in kept"


def test_a_title_with_terminal_escapes_lists_with_no_raw_control_byte_and_five_fields(tmp_path):
    p = tmp_path / "p"
    text = working_text(p).replace("title: Refuse a late booking", "title: x\x1b]0;OWNED\x07\u2028y")
    write_text_record(p, "bs-x-feed", "bs-x.2", text)

    listed = list_records(tmp_path, p)

    assert (listed.returncode, listed.stdout, listed.stderr) == (
        0,
        "working\t%s\tbs-x.2\tx\\x1b]0;OWNED\\x07\\u2028y\treview round 2\n" % p,
        "",
    ), "expected the control characters shown as escapes and the line kept to five fields"


def test_a_record_with_a_repeated_field_is_skipped_and_the_others_are_listed(tmp_path):
    p = tmp_path / "p"
    write_text_record(p, "bs-x-feed", "bs-x.2", working_text(p))
    twice = p / ".dispatch" / "bs-x-feed" / "work-status" / "bs-x.3"
    twice.write_text(working_text(p, "step: a\nstep: b\n"))

    listed = list_records(tmp_path, p)

    assert (listed.returncode, listed.stdout, skipped_line_for(listed.stderr, twice)) == (
        1,
        WORKING_LINE % p,
        [str(twice)],
    ), "expected the repeated step skipped with a reason, the other listed; stderr: " + listed.stderr


def test_a_fifo_is_skipped_without_being_opened(tmp_path):
    p = tmp_path / "p"
    write_text_record(p, "bs-x-feed", "bs-x.2", working_text(p))
    fifo = p / ".dispatch" / "bs-x-feed" / "work-status" / "bs-x.3"
    os.mkfifo(str(fifo))

    listed = list_within(20, p, cwd=tmp_path)

    assert (listed.returncode, listed.stdout, skipped_line_for(listed.stderr, fifo)) == (
        1,
        WORKING_LINE % p,
        [str(fifo)],
    ), "expected the fifo skipped with a reason and no hang; stderr: " + listed.stderr


def test_a_symlink_to_a_device_is_skipped_without_being_read(tmp_path):
    p = tmp_path / "p"
    write_text_record(p, "bs-x-feed", "bs-x.2", working_text(p))
    link = p / ".dispatch" / "bs-x-feed" / "work-status" / "bs-x.3"
    link.symlink_to("/dev/zero")

    listed = list_within(20, p, cwd=tmp_path)

    assert (listed.returncode, listed.stdout, skipped_line_for(listed.stderr, link)) == (
        1,
        WORKING_LINE % p,
        [str(link)],
    ), "expected the symlink skipped with a reason; stderr: " + listed.stderr[:300]


def record_file_of(p, size):
    path = p / ".dispatch" / "bs-x-feed" / "work-status" / "bs-x.2"
    path.parent.mkdir(parents=True)
    head = working_text(p)
    path.write_text(head + "colour: " + "x" * (size - len(head) - len("colour: ") - 1) + "\n")
    assert path.stat().st_size == size
    return path


def test_a_record_file_of_exactly_64_kib_is_listed(tmp_path):
    p = tmp_path / "p"
    record_file_of(p, 64 * 1024)

    listed = list_records(tmp_path, p)

    assert (listed.returncode, listed.stdout, listed.stderr) == (0, WORKING_LINE % p, ""), (
        "expected the file at the cap listed"
    )


def test_a_record_file_over_64_kib_is_skipped_with_a_reason(tmp_path):
    p = tmp_path / "p"
    big = record_file_of(p, 64 * 1024 + 1)

    listed = list_records(tmp_path, p)

    assert (listed.returncode, listed.stdout, skipped_line_for(listed.stderr, big)) == (
        1,
        "",
        [str(big)],
    ), "expected the file one byte over the cap skipped; stderr: " + listed.stderr[:300]


def test_a_project_path_with_glob_characters_lists_its_own_records_only(tmp_path):
    bracket = tmp_path / "proj[1]"
    plain = tmp_path / "proj1"
    write_text_record(bracket, "bs-x-feed", "bs-x.2", working_text(bracket))
    write_text_record(plain, "bs-y-feed", "bs-x.2", working_text(plain, "step: other\n"))

    listed = list_records(tmp_path, bracket)

    assert (listed.returncode, listed.stdout, listed.stderr) == (0, WORKING_LINE % bracket, ""), (
        "expected only proj[1]'s own record, not proj1's"
    )


def test_a_session_cwd_with_glob_characters_lists_its_own_records_only(tmp_path, sessions, running_pid):
    bracket = tmp_path / "proj[1]"
    plain = tmp_path / "proj1"
    write_session(sessions, running_pid, "3f2a9c1e", bracket)
    write_text_record(bracket, "bs-x-feed", "bs-x.2", working_text(bracket, session="3f2a9c1e", pid=running_pid))
    write_text_record(plain, "bs-y-feed", "bs-x.2", working_text(plain, "step: other\n", pid=running_pid))

    listed = list_across(tmp_path, sessions)

    assert (listed.returncode, listed.stdout, listed.stderr) == (0, WORKING_LINE % bracket, ""), (
        "expected only the session cwd's own record, not proj1's"
    )


@pytest.mark.parametrize("name", ["\u00b2.json", "0.json", "abc.json", "99999999999999999999.json"])
def test_a_session_file_whose_stem_is_not_a_running_pid_is_ignored_without_a_traceback(
    tmp_path, sessions, running_pid, name
):
    p = tmp_path / "p"
    q = tmp_path / "q"
    write_session(sessions, running_pid, "3f2a9c1e", p)
    (sessions / name).write_text(json.dumps({"sessionId": "c0ffee00", "cwd": str(q), "formerNames": []}))
    write_text_record(p, "bs-x-feed", "bs-x.2", working_text(p, session="3f2a9c1e", pid=running_pid))
    write_text_record(q, "bs-y-feed", "bs-x.2", working_text(q, "step: other\n", session="c0ffee00", pid=0))

    listed = list_across(tmp_path, sessions)

    assert (listed.returncode, listed.stdout, listed.stderr) == (0, WORKING_LINE % p, ""), (
        "expected the odd file ignored silently and its cwd's record not listed"
    )


@pytest.mark.parametrize("former", ["null", '"x"', "[1]", '["a"]'], ids=["null", "string", "numbers", "strings"])
def test_a_session_file_with_formernames_that_is_not_a_list_of_objects_is_skipped(
    tmp_path, sessions, running_pid, former
):
    p = tmp_path / "p"
    bad = sessions / ("%d.json" % running_pid)
    sessions.mkdir(parents=True)
    bad.write_text('{"sessionId": "3f2a9c1e", "cwd": "%s", "formerNames": %s}' % (p, former))
    write_text_record(p, "bs-x-feed", "bs-x.2", working_text(p, session="3f2a9c1e", pid=running_pid))

    listed = list_across(tmp_path, sessions)

    assert (listed.returncode, listed.stdout, skipped_line_for(listed.stderr, bad)) == (
        1,
        "",
        [str(bad)],
    ), "expected the session file skipped with a reason and no traceback; stderr: " + listed.stderr[:300]


def test_a_session_file_with_no_cwd_is_skipped_as_having_no_cwd(tmp_path, sessions, running_pid):
    bad = sessions / ("%d.json" % running_pid)
    sessions.mkdir(parents=True)
    bad.write_text('{"sessionId": "3f2a9c1e", "formerNames": []}')

    listed = list_across(tmp_path, sessions)

    assert (listed.returncode, listed.stdout, listed.stderr) == (
        1,
        "",
        "skipped %s: no cwd\n" % bad,
    ), "expected exactly the no cwd reason for the session file"


WITHOUT_SESSION = [f for f in running("build") if not f.startswith("session")]
BLOCKED_WITHOUT_SESSION = [
    "title=Refuse a late booking",
    "mode=in-session",
    "standing=blocked",
    "state=waiting on the human",
    "waiting on=human",
    "why=1 questions",
]


def test_the_session_fields_are_filled_from_the_calling_session(project, ledger, sessions):
    write_session(sessions, os.getpid(), "0123abcd", project)

    written = write_record(project, ledger, "bs-1", WITHOUT_SESSION, sessions=sessions)

    lines = (ledger / "work-status" / "bs-1").read_text().splitlines()
    assert (written.returncode, "session: 0123abcd" in lines, "session pid: %d" % os.getpid() in lines) == (
        0,
        True,
        True,
    ), "expected exit 0 and the record to read session: 0123abcd and session pid: %d; stderr: %r" % (
        os.getpid(),
        written.stderr,
    )


def test_a_write_with_no_session_file_for_any_parent_is_refused_and_the_record_is_kept(
    project, ledger, sessions
):
    sessions.mkdir()
    first = write_record(project, ledger, "bs-1", running("build"), sessions=sessions)
    path = ledger / "work-status" / "bs-1"
    before = path.read_bytes()
    assert (first.returncode, b"session: 3f2a9c1e\n" in before) == (
        0,
        True,
    ), "setup: expected a working record written; stderr: %r" % first.stderr

    refused = write_record(project, ledger, "bs-1", WITHOUT_SESSION, sessions=sessions)

    message = "session: no session file in %s for any parent process" % sessions
    assert (
        refused.returncode,
        refused.stderr,
        path.read_bytes() == before,
    ) == (2, message + "\n", True), "expected exit 2, stderr exactly %r and the record unchanged; stderr: %r" % (
        message,
        refused.stderr,
    )


def test_an_in_session_record_waiting_on_the_human_answers_in_the_calling_session(
    project, ledger, sessions
):
    write_session(sessions, os.getpid(), "0123abcd", project)

    written = write_record(project, ledger, "bs-1", BLOCKED_WITHOUT_SESSION, sessions=sessions)

    lines = (ledger / "work-status" / "bs-1").read_text().splitlines()
    assert (written.returncode, "answer in: 0123abcd" in lines) == (
        0,
        True,
    ), "expected exit 0 and the record to read answer in: 0123abcd; stderr: %r" % written.stderr


def test_a_dispatcher_record_waiting_on_the_human_without_answer_in_is_still_refused_naming_it(
    project, ledger, sessions
):
    write_session(sessions, os.getpid(), "0123abcd", project)
    fields = [f.replace("mode=in-session", "mode=dispatcher") for f in BLOCKED_WITHOUT_SESSION]

    refused = write_record(project, ledger, "bs-1", fields, sessions=sessions)

    assert (refused.returncode, "answer in" in refused.stderr, what_sits_in(ledger)) == (
        2,
        True,
        [],
    ), "expected exit 2, stderr naming answer in and nothing written; stderr: %r" % refused.stderr


@pytest.mark.parametrize("given", ["session=3f2a9c1e", "session pid=4242"])
def test_one_session_field_without_the_other_is_refused_and_writes_nothing(
    project, ledger, sessions, given
):
    write_session(sessions, os.getpid(), "0123abcd", project)

    refused = write_record(project, ledger, "bs-1", WITHOUT_SESSION + [given], sessions=sessions)

    message = "session: give session and session pid together or neither"
    assert (
        refused.returncode,
        refused.stderr,
        what_sits_in(ledger),
    ) == (2, message + "\n", []), "expected exit 2, stderr exactly %r and nothing written; stderr: %r" % (
        message,
        refused.stderr,
    )


@pytest.mark.parametrize("content", ["[1, 2]", "{}", '{"sessionId": 7}', "not json"])
def test_a_session_file_with_no_session_id_is_refused_naming_the_file(
    project, ledger, sessions, content
):
    sessions.mkdir()
    file = sessions / ("%d.json" % os.getpid())
    file.write_text(content)

    refused = write_record(project, ledger, "bs-1", WITHOUT_SESSION, sessions=sessions)

    message = "session: %s has no sessionId" % file
    assert (
        refused.returncode,
        refused.stderr,
        what_sits_in(ledger),
    ) == (2, message + "\n", []), "expected exit 2, stderr exactly %r and nothing written; stderr: %r" % (
        message,
        refused.stderr,
    )


def test_both_session_fields_given_skip_the_lookup(project, ledger, tmp_path):
    missing = tmp_path / "no-such-sessions-dir"

    written = write_record(project, ledger, "bs-1", running("build"), sessions=missing)

    lines = (ledger / "work-status" / "bs-1").read_text().splitlines()
    assert (written.returncode, "session: 3f2a9c1e" in lines, "session pid: 4242" in lines) == (
        0,
        True,
        True,
    ), "expected exit 0 with the given session fields kept and no lookup; stderr: %r" % written.stderr


def test_a_write_with_no_sessions_option_finds_the_session_file_in_the_home_directory(
    project, ledger, tmp_path
):
    home = tmp_path / "home"
    write_session(home / ".claude" / "sessions", os.getpid(), "0123abcd", project)

    written = write_record(project, ledger, "bs-1", WITHOUT_SESSION, home=home)

    lines = (ledger / "work-status" / "bs-1").read_text().splitlines()
    assert (written.returncode, "session: 0123abcd" in lines, "session pid: %d" % os.getpid() in lines) == (
        0,
        True,
        True,
    ), "expected the session found through ~/.claude/sessions; stderr: %r" % written.stderr


def test_a_write_with_too_few_arguments_exits_2_with_the_full_usage_line(project):
    refused = subprocess.run(
        [sys.executable, str(WRITE_RECORD)], cwd=str(project), capture_output=True, text=True
    )

    usage = (
        "usage: write-record [--asked-add <n>] [--sessions <dir>] "
        "<ledger dir> <unit id> <field>=<value>...\n"
    )
    assert (refused.returncode, refused.stderr) == (
        2,
        usage,
    ), "expected exit 2 and exactly the usage line; stderr: %r" % refused.stderr


def test_the_session_is_found_when_the_session_process_is_a_grandparent(project, ledger, sessions):
    write_session(sessions, os.getpid(), "0123abcd", project)

    written = subprocess.run(
        [
            "sh", "-c", '%s "$@"; exit $?' % "\"$0\"",
            sys.executable, str(WRITE_RECORD), "--sessions", str(sessions),
            str(ledger), "bs-1", *WITHOUT_SESSION,
        ],
        cwd=str(project),
        capture_output=True,
        text=True,
    )

    lines = (ledger / "work-status" / "bs-1").read_text().splitlines()
    assert (written.returncode, "session: 0123abcd" in lines, "session pid: %d" % os.getpid() in lines) == (
        0,
        True,
        True,
    ), "expected the session two levels up found; stderr: %r" % written.stderr


WAITS_ON_WORK = [
    "title=Feed",
    "mode=dispatcher",
    "session=3f2a9c1e",
    "session pid=4242",
    "standing=blocked",
    "state=waiting on other work",
    "waiting on=work",
]


def test_a_run_paused_for_other_work_is_written_and_listed_as_waiting_on_that_work(project, ledger):
    first = write_record(project, ledger, "bs-x", running("build"))
    assert first.returncode == 0, "setup: expected the working write to exit 0; stderr: %r" % first.stderr

    written = write_record(
        project,
        ledger,
        "bs-x",
        WAITS_ON_WORK + ["work=bs-y.2", "why=the new log format reaches main first"],
    )

    listed = list_records(project, project)
    assert written.returncode == 0, "expected the wait on other work to be written; stderr: %r" % written.stderr
    assert (fields_of(ledger / "work-status" / "bs-x"), listed.returncode, listed.stdout) == (
        {
            "version": "1",
            "unit": "bs-x",
            "title": "Feed",
            "mode": "dispatcher",
            "project": str(project),
            "session": "3f2a9c1e",
            "session pid": "4242",
            "standing": "blocked",
            "state": "waiting on other work",
            "asked": "0",
            "waiting on": "work",
            "work": "bs-y.2",
            "work project": str(project),
            "why": "the new log format reaches main first",
        },
        0,
        "blocked\t%s\tbs-x\tFeed\twaiting on work bs-y.2 in %s: the new log format reaches main first\n"
        % (project, project),
    ), "expected the record naming the work and its project, no answer in, and the listing's one line; stderr: %s" % (
        listed.stderr,
    )


def test_a_wait_on_other_work_without_the_work_is_refused_and_the_record_stays_working(project, ledger):
    first = write_record(project, ledger, "bs-x", running("build"))
    assert first.returncode == 0, "setup: expected the working write to exit 0; stderr: %r" % first.stderr
    path = ledger / "work-status" / "bs-x"
    before = path.read_bytes()

    refused = write_record(project, ledger, "bs-x", WAITS_ON_WORK + ["why=log first"])

    assert (
        refused.returncode,
        len(refused.stderr.splitlines()),
        refused.stderr.startswith("write-record: work:"),
        path.read_bytes() == before,
    ) == (2, 1, True, True), "expected exit 2, one stderr line naming work and the record unchanged; stderr: %r" % refused.stderr
