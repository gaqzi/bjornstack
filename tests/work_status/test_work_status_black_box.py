"""Black-box: the writer and the listing run as commands against a real git
repository.

The epic's pair is the first two tests (a story waiting on the owner, a record
missing its waiting on); the third and the fourth are the story's own third
scenario (a field of another standing) and the writer's
rename-over-a-temp-file rule. The feature-ready-to-land test and the
done-write-missing-a-field test are the done standing's pair. The
project-from-git cases are the writer's own contract. The landed standing's
pair is the two tests of a feature with leftovers and one with none; its
worktree-path, order and refusal cases need real git, so they sit here too.
A stopped chain waiting on a time has its own pair: written and listed with
the offset kept, and refused without an offset with the record kept. Every
rule of a field's value is a row in test_write_record_unit.py, not a
test here.
"""

import os
import subprocess
import sys

import pytest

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


def git(cwd, *args):
    subprocess.run(
        ["git", "-c", "user.name=t", "-c", "user.email=t@example.com", *args],
        cwd=str(cwd),
        check=True,
        capture_output=True,
    )


@pytest.fixture
def project(tmp_path):
    root = (tmp_path / "p").resolve()
    root.mkdir()
    git(root, "init", "-q")
    with open(str(root / ".git" / "info" / "exclude"), "a") as exclude:
        exclude.write(".dispatch/\n")
    return root


@pytest.fixture
def ledger(project):
    return project / ".dispatch" / "bs-x-feed"


def write_record(cwd, ledger_dir, unit, fields):
    return subprocess.run(
        [sys.executable, str(WRITE_RECORD), str(ledger_dir), unit, *fields],
        cwd=str(cwd),
        capture_output=True,
        text=True,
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
