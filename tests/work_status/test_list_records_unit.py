"""Rules of the listing as pure functions: parse_record and format_line, on literal data."""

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
