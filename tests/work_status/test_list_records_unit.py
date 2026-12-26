"""Rules of the listing as pure functions: parse_record and format_line, on literal data."""

import os

import pytest

from work_status.script_shim import LIST_RECORDS, WRITE_RECORD, load_script

lister = load_script(LIST_RECORDS)
writer = load_script(WRITE_RECORD)

BLOCKED_TEXT = (
    "version: 1\n"
    "unit: bs-x.2\n"
    "title: Refuse a late booking\n"
    "mode: in-session\n"
    "project: /tmp/p\n"
    "session: 3f2a9c1e\n"
    "session pid: 4242\n"
    "standing: blocked\n"
    "state: waiting on the human\n"
    "asked: 0\n"
    "waiting on: human\n"
    "why: 2 questions\n"
    "answer in: 3f2a9c1e\n"
)

BLOCKED = {
    "version": "1",
    "unit": "bs-x.2",
    "title": "Refuse a late booking",
    "mode": "in-session",
    "project": "/tmp/p",
    "session": "3f2a9c1e",
    "session pid": "4242",
    "standing": "blocked",
    "state": "waiting on the human",
    "asked": "0",
    "waiting on": "human",
    "why": "2 questions",
    "answer in": "3f2a9c1e",
}


def test_a_blocked_record_parses_to_its_fields():
    assert lister.parse_record(BLOCKED_TEXT) == BLOCKED, "expected every field of the record"


def test_what_the_writer_renders_the_listing_parses_back():
    rendered = writer.render(BLOCKED)

    assert lister.parse_record(rendered) == BLOCKED, "expected render then parse to round-trip"


def test_an_unknown_field_and_a_line_without_a_colon_are_ignored():
    text = BLOCKED_TEXT + "colour: red\nnot a field line\n"

    assert lister.parse_record(text) == BLOCKED, "expected unknown and colon-less lines dropped"


def test_a_repeated_field_is_collected_as_a_list():
    text = (
        "version: 1\n"
        "unit: bs-x\n"
        "leftover: a on main\n"
        "leftover: worktree-b not on main\n"
    )

    assert lister.parse_record(text) == {
        "version": "1",
        "unit": "bs-x",
        "leftover": ["a on main", "worktree-b not on main"],
    }, "expected leftover collected into a list"


def test_a_value_keeps_colons_after_the_first():
    text = "version: 1\nanswer in: uds:/tmp/s:1\n"

    assert lister.parse_record(text) == {
        "version": "1",
        "answer in": "uds:/tmp/s:1",
    }, "expected the split at the first colon only"


def test_a_version_other_than_1_is_not_a_record():
    assert lister.parse_record("version: 2\nunit: bs-x\n") is None, "expected None for version 2"


def test_a_version_line_that_is_not_first_is_not_a_record():
    assert lister.parse_record("unit: bs-x\nversion: 1\n") is None, "expected None when version is not first"


def test_an_empty_file_is_not_a_record():
    assert lister.parse_record("") is None, "expected None for an empty file"


def test_a_blocked_record_is_one_tab_separated_line():
    got = lister.format_line(BLOCKED)

    assert got == (
        "blocked\t/tmp/p\tbs-x.2\tRefuse a late booking\t"
        "waiting on human: 2 questions; answer in 3f2a9c1e"
    ), "expected standing, project, unit, title, then the blocked detail"


PAUSED_TEXT = (
    "version: 1\n"
    "unit: bs-x\n"
    "title: Feed\n"
    "mode: dispatcher\n"
    "project: /tmp/p\n"
    "session: 3f2a9c1e\n"
    "session pid: 4242\n"
    "standing: blocked\n"
    "state: paused until 14:45\n"
    "asked: 0\n"
    "waiting on: %s\n"
    "why: usage pause\n"
)


@pytest.mark.parametrize("time", ["2026-12-18T14:45:00+01:00", "2026-12-18T13:45:00Z"])
def test_a_time_blocked_record_read_from_its_text_ends_waiting_until_the_time_given(time):
    record = lister.parse_record(PAUSED_TEXT % time)

    got = lister.format_line(record)

    assert got == "blocked\t/tmp/p\tbs-x\tFeed\twaiting until %s: usage pause" % time, (
        "expected the line to end waiting until the time as written"
    )


@pytest.mark.parametrize(
    "why,want",
    [
        ("3 questions", "waiting on human: 3 questions; answer in 3f2a9c1e"),
        ("failed: wake-up unset", "waiting on human: failed: wake-up unset; answer in 3f2a9c1e"),
    ],
)
def test_a_human_blocked_record_ends_waiting_on_human_with_its_why(why, want):
    got = lister.format_line(dict(BLOCKED, why=why))

    assert got == "blocked\t/tmp/p\tbs-x.2\tRefuse a late booking\t" + want, (
        "expected the human wait detail for why %r" % why
    )


def test_a_failed_record_read_from_its_text_ends_waiting_on_human_with_the_whole_why():
    text = BLOCKED_TEXT.replace("state: waiting on the human", "state: failed").replace(
        "why: 2 questions", "why: failed: wake-up unset"
    )

    got = lister.format_line(lister.parse_record(text))

    assert got == (
        "blocked\t/tmp/p\tbs-x.2\tRefuse a late booking\t"
        "waiting on human: failed: wake-up unset; answer in 3f2a9c1e"
    ), "expected the why split at the first colon only and listed whole"


def test_what_the_writer_renders_for_a_time_wait_the_listing_parses_back():
    paused = {
        "version": "1",
        "unit": "bs-x",
        "title": "Feed",
        "mode": "dispatcher",
        "project": "/tmp/p",
        "session": "3f2a9c1e",
        "session pid": "4242",
        "standing": "blocked",
        "state": "paused until 14:45",
        "asked": "0",
        "waiting on": "2026-12-18T14:45:00+01:00",
        "why": "usage pause",
    }

    assert lister.parse_record(writer.render(paused)) == paused, "expected render then parse to round-trip"


def test_a_working_record_is_one_tab_separated_line_ending_in_its_step():
    working = {
        "unit": "bs-x.2",
        "title": "Refuse a late booking",
        "project": "/tmp/p",
        "standing": "working",
        "state": "running",
        "step": "review round 2",
    }

    got = lister.format_line(working)

    assert got == "working\t/tmp/p\tbs-x.2\tRefuse a late booking\treview round 2", (
        "expected standing, project, unit, title, then the step"
    )


DONE = {
    "version": "1",
    "unit": "bs-x",
    "title": "Refuse a late booking",
    "mode": "dispatcher",
    "project": "/tmp/p",
    "session": "3f2a9c1e",
    "session pid": "4242",
    "standing": "done",
    "state": "ready to land",
    "asked": "0",
    "land": "feature bs-x",
    "branch": "worktree-bs-x-feed",
    "at": "4f1c0d2a9b8e7f6a5b4c3d2e1f0a9b8c7d6e5f4a",
}


def test_a_done_record_is_one_tab_separated_line_ending_in_what_to_land():
    got = lister.format_line(DONE)

    assert got == (
        "done\t/tmp/p\tbs-x\tRefuse a late booking\t"
        "land feature bs-x: worktree-bs-x-feed at 4f1c0d2a9b8e7f6a5b4c3d2e1f0a9b8c7d6e5f4a"
    ), "expected standing, project, unit, title, then land, branch and at"


def test_what_the_writer_renders_for_a_done_record_the_listing_parses_back():
    rendered = writer.render(DONE)

    assert lister.parse_record(rendered) == DONE, "expected render then parse to round-trip a done record"


def at(standing, project, unit):
    return {"standing": standing, "project": project, "unit": unit}


def test_records_order_by_standing_then_project_then_unit():
    records = [
        at("landed", "/p1", "u1"),
        at("working", "/p1", "u1"),
        at("blocked", "/p2", "u1"),
        at("blocked", "/p1", "u2"),
        at("blocked", "/p1", "u1"),
        at("done", "/p2", "u1"),
    ]

    got = sorted(records, key=lister.sort_key)

    assert got == [
        at("done", "/p2", "u1"),
        at("blocked", "/p1", "u1"),
        at("blocked", "/p1", "u2"),
        at("blocked", "/p2", "u1"),
        at("working", "/p1", "u1"),
        at("landed", "/p1", "u1"),
    ], "expected done, blocked, working, landed, then by project, then by unit"


LANDED = {
    "version": "1",
    "unit": "bs-x",
    "title": "Refuse a late booking",
    "mode": "dispatcher",
    "project": "/tmp/p",
    "session": "3f2a9c1e",
    "session pid": "4242",
    "standing": "landed",
    "state": "landed",
    "asked": "0",
    "main at": "9e8d7c6b5a49382716059483726150493827160a",
    "leftover": ["worktree-bs-x-feed on main", "worktree-bs-x.3-retry not on main"],
}


def landed_line(detail):
    return "landed\t/tmp/p\tbs-x\tRefuse a late booking\t" + detail


def test_a_landed_record_names_its_leftovers_not_on_main():
    got = lister.format_line(LANDED)

    assert got == landed_line("1 not on main: worktree-bs-x.3-retry"), (
        "expected the count and the name of the leftover not on main"
    )


def test_a_landed_record_names_each_leftover_not_on_main_in_order():
    record = dict(
        LANDED,
        leftover=[
            "worktree-b not on main",
            "worktree-c on main",
            "/tmp/p/.claude/worktrees/a not on main",
        ],
    )

    got = lister.format_line(record)

    assert got == landed_line("2 not on main: worktree-b, /tmp/p/.claude/worktrees/a"), (
        "expected both names not on main in the order given, none on main"
    )


def test_a_landed_record_with_every_leftover_on_main_says_nothing_left():
    got = lister.format_line(dict(LANDED, leftover=["worktree-bs-x-feed on main"]))

    assert got == landed_line("nothing left"), "expected nothing left when none is not on main"


def test_a_landed_record_with_no_leftover_says_nothing_left():
    record = dict(LANDED)
    del record["leftover"]

    got = lister.format_line(record)

    assert got == landed_line("nothing left"), "expected nothing left without a leftover field"


def test_what_the_writer_renders_for_a_landed_record_the_listing_parses_back():
    rendered = writer.render(LANDED)

    assert lister.parse_record(rendered) == LANDED, "expected render then parse to round-trip a landed record"


def test_what_the_writer_renders_for_a_landed_record_with_one_leftover_is_listed():
    record = dict(LANDED, leftover=["worktree-bs-x.3-retry not on main"])

    parsed = lister.parse_record(writer.render(record))

    assert lister.format_line(parsed) == landed_line("1 not on main: worktree-bs-x.3-retry"), (
        "expected the one rendered leftover line to list as one not on main"
    )


def session(pid, session_id, former=()):
    return {
        "pid": pid,
        "sessionId": session_id,
        "cwd": "/tmp/p",
        "formerNames": [{"sessionId": f} for f in former],
    }


WORKING = {
    "unit": "bs-x.2",
    "title": "Refuse a late booking",
    "project": "/tmp/p",
    "standing": "working",
    "state": "running",
    "step": "review round 2",
    "session": "3f2a9c1e",
    "session pid": "5151",
}


def always(pid):
    return True


def never(pid):
    return False


@pytest.mark.parametrize(
    "sessions,is_running,want",
    [
        ({"5151": session(5151, "3f2a9c1e")}, always, True),
        ({"5151": session(5151, "a1b2c3d4", former=["3f2a9c1e"])}, always, True),
        ({"5151": session(5151, "a1b2c3d4", former=["00000000"])}, always, False),
        ({"5151": session(5151, "3f2a9c1e")}, never, False),
        ({"5252": session(5252, "3f2a9c1e")}, always, False),
        ({}, always, False),
    ],
    ids=[
        "its session file names it and the process runs",
        "a former name of the session names it",
        "the session file names another session and no former name",
        "the process is not running",
        "no session file has its pid",
        "no session files",
    ],
)
def test_a_record_is_live_when_a_running_session_with_its_pid_owns_its_session(
    sessions, is_running, want
):
    assert lister.is_live(WORKING, sessions, is_running) is want, "expected liveness %s" % want


def test_is_running_is_asked_about_the_records_pid_as_a_number():
    def only_the_number_5151(pid):
        return pid == 5151

    got = lister.is_live(WORKING, {"5151": session(5151, "3f2a9c1e")}, only_the_number_5151)

    assert got is True, "expected the pid 5151 asked as the number, not the string"


def test_a_stopped_working_record_ends_with_stopped_after_its_step():
    got = lister.format_line(WORKING, stopped=True)

    assert got == "working\t/tmp/p\tbs-x.2\tRefuse a late booking\treview round 2 [stopped]", (
        "expected [stopped] after the step"
    )


def test_a_stopped_blocked_record_ends_with_stopped_after_its_detail():
    got = lister.format_line(BLOCKED, stopped=True)

    assert got == (
        "blocked\t/tmp/p\tbs-x.2\tRefuse a late booking\t"
        "waiting on human: 2 questions; answer in 3f2a9c1e [stopped]"
    ), "expected [stopped] after the blocked detail"


@pytest.mark.parametrize("record", [DONE, LANDED], ids=["done", "landed"])
def test_a_done_or_landed_record_is_never_marked_stopped(record):
    assert lister.format_line(record, stopped=True) == lister.format_line(record), (
        "expected no mark on a %s record" % record["standing"]
    )


def test_a_single_leftover_line_parses_to_a_list_of_one():
    text = "version: 1\nleftover: worktree-b not on main\n"

    assert lister.parse_record(text) == {
        "version": "1",
        "leftover": ["worktree-b not on main"],
    }, "expected a lone leftover kept as a list"


def test_a_repeated_field_other_than_leftover_is_kept_as_a_list():
    text = "version: 1\nstep: a\nstep: b\n"

    assert lister.parse_record(text) == {
        "version": "1",
        "step": ["a", "b"],
    }, "expected both values of the repeated step kept"


@pytest.mark.parametrize("record", [BLOCKED, WORKING, DONE, LANDED], ids=["blocked", "working", "done", "landed"])
def test_a_complete_record_has_no_refusal(record):
    assert lister.refusal_of(record) is None, "expected no reason to refuse a %s record" % record["standing"]


def without(record, field):
    return {f: v for f, v in record.items() if f != field}


@pytest.mark.parametrize(
    "record,named",
    [
        (without(WORKING, "standing"), "standing"),
        (without(WORKING, "project"), "project"),
        (without(WORKING, "unit"), "unit"),
        (without(WORKING, "title"), "title"),
        (without(WORKING, "step"), "step"),
        (without(BLOCKED, "waiting on"), "waiting on"),
        (without(BLOCKED, "why"), "why"),
        (without(BLOCKED, "answer in"), "answer in"),
        (without(DONE, "land"), "land"),
        (without(DONE, "branch"), "branch"),
        (without(DONE, "at"), "at"),
        (dict(WORKING, step=["a", "b"]), "step"),
        (dict(WORKING, title=["a", "b"]), "title"),
    ],
    ids=[
        "no standing", "no project", "no unit", "no title", "working without step",
        "blocked without waiting on", "blocked without why", "blocked on human without answer in",
        "done without land", "done without branch", "done without at",
        "step given twice", "title given twice",
    ],
)
def test_a_record_lacking_a_field_its_detail_needs_is_refused_naming_it(record, named):
    got = lister.refusal_of(record)

    assert isinstance(got, str) and named in got, "expected a reason naming %r, got %r" % (named, got)


def test_a_repeated_field_is_refused_as_given_more_than_once():
    got = lister.refusal_of(dict(WORKING, step=["a", "b"]))

    assert got == "step given more than once", "expected the repeated field named"


def test_a_standing_the_listing_does_not_show_is_refused():
    got = lister.refusal_of(dict(WORKING, standing="paused"))

    assert isinstance(got, str) and "standing" in got, "expected a reason about the standing, got %r" % (got,)


def test_a_blocked_record_waiting_on_a_time_needs_no_answer_in():
    record = without(dict(BLOCKED, **{"waiting on": "2026-12-18T14:45:00+01:00"}), "answer in")

    assert lister.refusal_of(record) is None, "expected answer in required only when waiting on human"


def test_a_record_with_a_session_and_a_numeric_session_pid_has_no_session_refusal():
    assert lister.session_refusal_of(WORKING) is None, "expected no session refusal"


@pytest.mark.parametrize(
    "record,named",
    [
        (without(WORKING, "session"), "session"),
        (without(WORKING, "session pid"), "session pid"),
        (dict(WORKING, **{"session pid": "x1"}), "session pid"),
        (dict(WORKING, **{"session pid": ""}), "session pid"),
    ],
    ids=["no session", "no session pid", "session pid not a number", "empty session pid"],
)
def test_a_record_lacking_a_session_or_a_numeric_session_pid_is_refused(record, named):
    got = lister.session_refusal_of(record)

    assert isinstance(got, str) and named in got, "expected a reason naming %r, got %r" % (named, got)


@pytest.mark.parametrize(
    "text,want",
    [
        ("plain text", "plain text"),
        ("x\x1b]0;OWNED\x07", "x\\x1b]0;OWNED\\x07"),
        ("a\tb\rc\nd", "a\\x09b\\x0dc\\x0ad"),
        ("del\x7f", "del\\x7f"),
        ("c1\x85\x9f", "c1\\x85\\x9f"),
        ("sep\u2028\u2029", "sep\\u2028\\u2029"),
        ("caf\u00e9 \u2713", "caf\u00e9 \u2713"),
    ],
    ids=["plain", "escape and bell", "tab return newline", "delete", "C1", "line and paragraph separator", "printable non-ASCII"],
)
def test_visible_replaces_control_characters_with_an_escape_and_keeps_the_rest(text, want):
    assert lister.visible(text) == want, "expected control characters shown as escapes"


def test_a_line_shows_no_raw_control_character_in_any_field():
    record = dict(
        WORKING,
        title="t\x1b[2J",
        project="/p\x07",
        unit="u\r1",
        step="s\u2028x",
    )

    got = lister.format_line(record)

    assert got == "working\t/p\\x07\tu\\x0d1\tt\\x1b[2J\ts\\u2028x", (
        "expected every printed value escaped and still five tab-separated fields"
    )


def test_a_landed_leftover_name_is_shown_escaped():
    got = lister.format_line(dict(LANDED, leftover=["wt\x1b not on main"]))

    assert got == landed_line("1 not on main: wt\\x1b"), "expected the leftover name escaped"


def test_a_blocked_detail_shows_why_and_answer_in_escaped():
    record = dict(BLOCKED, why="w\r", **{"answer in": "uds:/tmp/a\x1b"})

    got = lister.format_line(record)

    assert got.endswith("waiting on human: w\\x0d; answer in uds:/tmp/a\\x1b"), (
        "expected why and answer in escaped"
    )


@pytest.mark.parametrize(
    "field, want",
    [
        ("land", "land fe\\x1b]0;OWNED\\x07: worktree-bs-x-feed at 4f1c0d2a9b8e7f6a5b4c3d2e1f0a9b8c7d6e5f4a"),
        ("branch", "land feature bs-x: wt\\x1b]0;OWNED\\x07 at 4f1c0d2a9b8e7f6a5b4c3d2e1f0a9b8c7d6e5f4a"),
        ("at", "land feature bs-x: worktree-bs-x-feed at 4f1\\x1b]0;OWNED\\x07"),
    ],
    ids=["land", "branch", "at"],
)
def test_a_done_detail_shows_land_branch_and_at_escaped(field, want):
    value = {"land": "fe\x1b]0;OWNED\x07", "branch": "wt\x1b]0;OWNED\x07", "at": "4f1\x1b]0;OWNED\x07"}[field]

    got = lister.format_line(dict(DONE, **{field: value}))

    assert got.endswith(want), "expected the %s escaped in the done detail" % field


@pytest.mark.parametrize("pid", [1, 2**20 + 7], ids=["init, owned by root", "a pid that does not exist"])
def test_process_runs_asks_about_a_literal_pid(pid):
    if pid == 1 and os.geteuid() == 0:
        pytest.skip("as root, kill of pid 1 does not raise PermissionError")

    assert lister.process_runs(pid) is (pid == 1), "expected pid 1 to run and the unused pid not to"


def test_process_runs_is_true_for_a_process_owned_by_another_user_when_not_root():
    if os.geteuid() == 0:
        pytest.skip("as root, kill of pid 1 does not raise PermissionError")

    assert lister.process_runs(1) is True, "expected PermissionError to mean the pid runs"


def test_a_pid_too_large_for_the_system_does_not_run():
    assert lister.process_runs(99999999999999999999) is False, "expected OverflowError to mean not running"


def test_the_ledger_pattern_is_the_first_pattern():
    assert lister.LEDGER_PATTERN == lister.PATTERNS[0], "expected the cwd ledger pattern named"


WAITS_ON_WORK_TEXT = (
    "version: 1\n"
    "unit: bs-x\n"
    "title: Feed\n"
    "mode: dispatcher\n"
    "project: /tmp/p\n"
    "session: 3f2a9c1e\n"
    "session pid: 4242\n"
    "standing: blocked\n"
    "state: waiting on other work\n"
    "asked: 0\n"
    "waiting on: work\n"
    "work: worker-log-format\n"
    "work project: /tmp/q\n"
    "why: the new log format reaches main first\n"
)


def test_a_record_waiting_on_work_ends_naming_the_work_its_project_and_why():
    got = lister.format_line(lister.parse_record(WAITS_ON_WORK_TEXT))

    assert got == (
        "blocked\t/tmp/p\tbs-x\tFeed\t"
        "waiting on work worker-log-format in /tmp/q: the new log format reaches main first"
    ), "expected the detail waiting on work <work> in <work project>: <why>"


def test_a_wait_on_work_shows_its_work_work_project_and_why_escaped():
    text = (
        WAITS_ON_WORK_TEXT.replace("worker-log-format", "w\x1b")
        .replace("/tmp/q", "/tmp/q\x07")
        .replace("the new log format reaches main first", "y\r")
    )

    got = lister.format_line(lister.parse_record(text))

    assert got == "blocked\t/tmp/p\tbs-x\tFeed\twaiting on work w\\x1b in /tmp/q\\x07: y\\x0d", (
        "expected the three values of the detail escaped"
    )


PROGRESS_LINES = (
    "stories: 4\n"
    "stories done: 2\n"
    "last step: bs-x.2\n"
    "started: 2026-12-26T06:00:00Z\n"
    "timed to: 2026-12-26T08:00:00Z\n"
    "worked: 6000\n"
    "waited: 120\n"
    "story times: 3600 2400\n"
)


def test_a_record_with_a_progress_group_lists_the_line_it_lists_without_it(tmp_path, capsys):
    directory = tmp_path / ".dispatch" / "bs-x-feed" / "work-status"
    directory.mkdir(parents=True)
    (directory / "bs-x.2").write_text(BLOCKED_TEXT.replace("asked: 0\n", "asked: 0\n" + PROGRESS_LINES))

    got = lister.main([str(tmp_path)])

    out, err = capsys.readouterr()
    assert (got, out, err) == (
        0,
        "blocked\t/tmp/p\tbs-x.2\tRefuse a late booking\twaiting on human: 2 questions; answer in 3f2a9c1e\n",
        "",
    ), "expected the group to change nothing in the listing"


@pytest.mark.parametrize(
    "line,field",
    [
        ("work: worker-log-format\n", "work"),
        ("work project: /tmp/q\n", "work project"),
    ],
    ids=[
        "a wait on work without its work is skipped naming work",
        "a wait on work without its work project is skipped naming it",
    ],
)
def test_a_record_waiting_on_work_that_lacks_a_field_is_skipped_and_the_others_are_listed(
    tmp_path, capsys, line, field
):
    directory = tmp_path / ".dispatch" / "bs-x-feed" / "work-status"
    directory.mkdir(parents=True)
    (directory / "bs-x").write_text(WAITS_ON_WORK_TEXT.replace(line, ""))
    (directory / "bs-x.2").write_text(BLOCKED_TEXT)

    got = lister.main([str(tmp_path)])

    out, err = capsys.readouterr()
    assert (got, out, err) == (
        1,
        "blocked\t/tmp/p\tbs-x.2\tRefuse a late booking\twaiting on human: 2 questions; answer in 3f2a9c1e\n",
        "skipped %s: missing field %s\n" % (directory / "bs-x", field),
    ), "expected the record lacking %s skipped, the other listed and exit 1" % field
