"""Rules of the listing as pure functions: parse_record and format_line, on literal data."""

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


def test_a_landed_record_with_a_single_leftover_string_names_it():
    got = lister.format_line(dict(LANDED, leftover="worktree-bs-x.3-retry not on main"))

    assert got == landed_line("1 not on main: worktree-bs-x.3-retry"), (
        "expected a lone leftover, parsed as a string, treated as a list of one"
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
