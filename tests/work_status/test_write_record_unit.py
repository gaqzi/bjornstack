"""Rules of the writer as pure functions: validate and render, on literal data."""

import datetime
import json
import os
import subprocess

import pytest

from work_status.script_shim import WRITE_RECORD, load_script

script = load_script(WRITE_RECORD)

UUID = "123e4567-e89b-12d3-a456-426614174000"


def blocked(overrides=None):
    fields = {
        "title": "Refuse a late booking",
        "mode": "in-session",
        "session": "3f2a9c1e",
        "session pid": "4242",
        "standing": "blocked",
        "state": "waiting on the human",
        "waiting on": "human",
        "why": "2 questions",
        "answer in": "3f2a9c1e",
    }
    fields.update(overrides or {})
    return fields


def paused(overrides=None):
    fields = blocked(
        {
            "state": "paused until 14:45",
            "waiting on": "2026-12-18T14:45:00+01:00",
            "why": "usage pause",
        }
    )
    del fields["answer in"]
    fields.update(overrides or {})
    return fields


def working(overrides=None):
    fields = {
        "title": "Refuse a late booking",
        "mode": "in-session",
        "session": "3f2a9c1e",
        "session pid": "4242",
        "standing": "working",
        "state": "running",
        "step": "review round 2",
    }
    fields.update(overrides or {})
    return fields


def without(field):
    fields = blocked()
    del fields[field]
    return fields


def test_a_full_blocked_record_is_valid():
    assert script.validate(blocked()) is None, "expected the full blocked set to be valid"


def test_render_writes_one_field_per_line_in_order_with_a_trailing_newline():
    full = {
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

    got = script.render(full)

    assert got == (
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
    ), "expected render to give one '<field>: <value>' line per field, in order"


def test_a_full_working_record_is_valid():
    assert script.validate(working()) is None, "expected the full working set to be valid"


def test_render_writes_a_failed_state_and_a_why_holding_a_colon_as_given():
    got = script.render(blocked({"state": "failed", "why": "failed: wake-up unset"}))

    assert got.splitlines()[-4:] == [
        "state: failed",
        "waiting on: human",
        "why: failed: wake-up unset",
        "answer in: 3f2a9c1e",
    ], "expected state: failed and why: failed: wake-up unset written as given"


def test_render_puts_step_right_after_asked():
    full = {
        "version": "1",
        "unit": "bs-x.2",
        "title": "Refuse a late booking",
        "mode": "in-session",
        "project": "/tmp/p",
        "session": "3f2a9c1e",
        "session pid": "4242",
        "standing": "working",
        "state": "running",
        "asked": "0",
        "step": "review round 2",
    }

    got = script.render(full)

    assert got.endswith("state: running\nasked: 0\nstep: review round 2\n"), (
        "expected step on the line right after asked, got %r" % got
    )


@pytest.mark.parametrize("field", ["title", "mode", "session", "session pid", "standing", "state", "step"])
def test_a_working_record_missing_a_required_field_is_refused_naming_it(field):
    fields = working()
    del fields[field]

    got = script.validate(fields)

    assert isinstance(got, str) and got.startswith(field + ":"), (
        "expected a one-line message starting with %r, got %r" % (field + ":", got)
    )


@pytest.mark.parametrize(
    "field,value",
    [
        ("waiting on", "human"),
        ("why", "2 questions"),
        ("answer in", "3f2a9c1e"),
        ("branch", "worktree-bs-x-feed"),
        ("land", "the feed"),
        ("at", "a" * 40),
        ("main at", "b" * 40),
        ("leftover", "worktree-bs-x-feed on main"),
    ],
)
def test_a_working_record_with_a_field_of_another_group_is_refused_naming_it(field, value):
    got = script.validate(working({field: value}))

    assert isinstance(got, str) and got.startswith(field + ":"), (
        "expected a refusal starting with %r, got %r" % (field + ":", got)
    )


@pytest.mark.parametrize("step", ["", "two\nlines", " leading", "trailing "])
def test_an_empty_multi_line_or_padded_step_is_refused_naming_step(step):
    got = script.validate(working({"step": step}))

    assert isinstance(got, str) and got.startswith("step:"), (
        "expected a refusal starting with step: for %r, got %r" % (step, got)
    )


@pytest.mark.parametrize(
    "field",
    [
        "title",
        "mode",
        "session",
        "session pid",
        "standing",
        "state",
        "waiting on",
        "why",
        "answer in",
    ],
)
def test_a_missing_required_field_is_refused_naming_it(field):
    got = script.validate(without(field))

    assert isinstance(got, str) and got.startswith(field + ":"), (
        "expected a one-line message starting with %r, got %r" % (field + ":", got)
    )


@pytest.mark.parametrize(
    "field,value",
    [
        ("branch", "worktree-bs-x-feed"),
        ("land", "the feed"),
        ("at", "a" * 40),
        ("step", "build"),
        ("main at", "b" * 40),
        ("leftover", "worktree-bs-x-feed on main"),
    ],
)
def test_a_field_of_another_group_is_refused_naming_it(field, value):
    got = script.validate(blocked({field: value}))

    assert isinstance(got, str) and got.startswith(field + ":"), (
        "expected a refusal starting with %r, got %r" % (field + ":", got)
    )


def test_an_unknown_field_is_refused_naming_it():
    got = script.validate(blocked({"colour": "red"}))

    assert isinstance(got, str) and got.startswith("colour:"), (
        "expected a refusal starting with colour:, got %r" % (got,)
    )


@pytest.mark.parametrize(
    "field,value",
    [
        ("project", "/tmp/elsewhere"),
        ("unit", "bs-y.9"),
        ("version", "2"),
        ("asked", "5"),
    ],
)
def test_a_field_the_writer_works_out_itself_is_refused_naming_it(field, value):
    got = script.validate(blocked({field: value}))

    assert isinstance(got, str) and got.startswith(field + ":"), (
        "expected a refusal starting with %r, got %r" % (field + ":", got)
    )


@pytest.mark.parametrize(
    "field,value",
    [
        ("title", ""),
        ("why", ""),
        ("state", "two\nlines"),
        ("title", "two\nlines"),
        ("why", " leading"),
        ("why", "trailing "),
        ("state", " leading"),
    ],
)
def test_an_empty_multi_line_or_padded_value_is_refused_naming_the_field(field, value):
    got = script.validate(blocked({field: value}))

    assert isinstance(got, str) and got.startswith(field + ":"), (
        "expected a refusal starting with %r for value %r, got %r" % (field + ":", value, got)
    )


@pytest.mark.parametrize("mode", ["dispatcher", "in-session"])
def test_both_modes_are_valid(mode):
    assert script.validate(blocked({"mode": mode})) is None, "expected mode %r valid" % mode


@pytest.mark.parametrize("mode", ["session", "Dispatcher", "other"])
def test_a_mode_outside_the_two_is_refused_naming_mode(mode):
    got = script.validate(blocked({"mode": mode}))

    assert isinstance(got, str) and got.startswith("mode:"), "expected a refusal starting with mode:, got %r" % (got,)


@pytest.mark.parametrize("session", ["3f2a9c1e", UUID, "abcdef01"])
def test_a_session_of_eight_hex_or_a_uuid_is_valid(session):
    assert script.validate(blocked({"session": session})) is None, "expected %r valid" % session


@pytest.mark.parametrize(
    "session", ["3f2a9c1", "3f2a9c1ee", "3f2a9c1g", "123e4567-e89b-12d3-a456-42661417400", "alice"]
)
def test_a_session_that_is_neither_eight_hex_nor_a_uuid_is_refused_naming_session(session):
    got = script.validate(blocked({"session": session}))

    assert isinstance(got, str) and got.startswith("session:"), (
        "expected a refusal starting with session: for %r, got %r" % (session, got)
    )


@pytest.mark.parametrize("pid", ["0", "-1", "4.2", "abc", "04242x"])
def test_a_session_pid_that_is_not_a_positive_integer_is_refused_naming_it(pid):
    got = script.validate(blocked({"session pid": pid}))

    assert isinstance(got, str) and got.startswith("session pid:"), (
        "expected a refusal starting with session pid: for %r, got %r" % (pid, got)
    )


@pytest.mark.parametrize(
    "waiting_on",
    [
        "soon",
        "2026-12-18",
        "2026-12-18T14:45",
        "2026-12-18T14:45:00",
        "2026-13-45T00:00:00Z",
        "2026-12-18T14:45:00+24:00",
        "2026-12-18T14:45:00+01:60",
        "Human",
    ],
)
def test_waiting_on_that_is_neither_human_nor_a_time_with_an_offset_is_refused_naming_it(waiting_on):
    got = script.validate(paused({"waiting on": waiting_on}))

    assert isinstance(got, str) and got.startswith("waiting on:"), (
        "expected a refusal starting with waiting on: for %r, got %r" % (waiting_on, got)
    )


@pytest.mark.parametrize("waiting_on", ["2026-12-18T14:45:00+01:00", "2026-12-18T13:45:00Z"])
def test_a_blocked_record_waiting_on_a_time_with_an_offset_is_valid(waiting_on):
    assert script.validate(paused({"waiting on": waiting_on})) is None, (
        "expected a time wait with no answer in to be valid for %r" % waiting_on
    )


def test_render_keeps_the_time_as_given_and_writes_no_answer_in():
    full = dict(
        paused(),
        version="1",
        unit="bs-x",
        project="/tmp/p",
        asked="0",
    )

    got = script.render(full)

    assert got.endswith(
        "state: paused until 14:45\nasked: 0\n"
        "waiting on: 2026-12-18T14:45:00+01:00\nwhy: usage pause\n"
    ), "expected the offset kept and no answer in line, got %r" % got


def test_a_time_wait_carrying_answer_in_is_refused_naming_answer_in():
    got = script.validate(paused({"answer in": "3f2a9c1e"}))

    assert isinstance(got, str) and got.startswith("answer in:"), (
        "expected a refusal starting with answer in:, got %r" % (got,)
    )


def test_a_time_wait_missing_why_is_refused_naming_why():
    fields = paused()
    del fields["why"]

    got = script.validate(fields)

    assert isinstance(got, str) and got.startswith("why:"), (
        "expected a refusal starting with why:, got %r" % (got,)
    )


def test_a_human_wait_missing_answer_in_is_refused_naming_answer_in():
    got = script.validate(without("answer in"))

    assert isinstance(got, str) and got.startswith("answer in:"), (
        "expected a refusal starting with answer in:, got %r" % (got,)
    )


def test_a_human_wait_whose_why_holds_a_colon_is_valid():
    assert script.validate(blocked({"state": "failed", "why": "failed: wake-up unset"})) is None, (
        "expected why 'failed: wake-up unset' valid"
    )


@pytest.mark.parametrize("standing", ["paused", "junk"])
def test_a_standing_this_writer_does_not_take_is_refused_naming_standing(standing):
    got = script.validate(blocked({"standing": standing}))

    assert isinstance(got, str) and got.startswith("standing:"), (
        "expected a refusal starting with standing: for %r, got %r" % (standing, got)
    )


@pytest.mark.parametrize(
    "answer_in", ["3f2a9c1e", UUID, "uds:/tmp/claude/sock", "uds:/a"]
)
def test_an_answer_in_of_a_session_id_or_an_absolute_uds_address_is_valid(answer_in):
    assert script.validate(blocked({"answer in": answer_in})) is None, (
        "expected %r valid" % answer_in
    )


@pytest.mark.parametrize(
    "answer_in",
    ["3f2a9c1", "uds:relative/sock", "uds:", "uds:/", "alice", "/tmp/sock", "UDS:/tmp/s"],
)
def test_an_answer_in_of_any_other_form_is_refused_naming_it(answer_in):
    got = script.validate(blocked({"answer in": answer_in}))

    assert isinstance(got, str) and got.startswith("answer in:"), (
        "expected a refusal starting with answer in: for %r, got %r" % (answer_in, got)
    )


HEAD = "4f1c0d2a9b8e7f6a5b4c3d2e1f0a9b8c7d6e5f4a"


def done(overrides=None):
    fields = {
        "title": "Refuse a late booking",
        "mode": "dispatcher",
        "session": "3f2a9c1e",
        "session pid": "4242",
        "standing": "done",
        "state": "ready to land",
        "land": "feature bs-x",
        "branch": "worktree-bs-x-feed",
        "at": HEAD,
    }
    fields.update(overrides or {})
    return fields


def test_a_full_done_record_is_valid():
    assert script.validate(done()) is None, "expected the full done set to be valid"


def test_render_puts_land_branch_and_at_after_asked_in_that_order():
    full = done({"version": "1", "unit": "bs-x", "project": "/tmp/p", "asked": "0"})

    got = script.render(full)

    assert got.endswith(
        "state: ready to land\nasked: 0\nland: feature bs-x\n"
        "branch: worktree-bs-x-feed\nat: " + HEAD + "\n"
    ), "expected land, branch, at after asked in that order, got %r" % got


@pytest.mark.parametrize("field", ["title", "mode", "session", "session pid", "state", "land", "branch", "at"])
def test_a_done_record_missing_a_required_field_is_refused_naming_it(field):
    fields = done()
    del fields[field]

    got = script.validate(fields)

    assert isinstance(got, str) and got.startswith(field + ":"), (
        "expected a one-line message starting with %r, got %r" % (field + ":", got)
    )


@pytest.mark.parametrize(
    "field,value",
    [
        ("step", "build"),
        ("waiting on", "human"),
        ("why", "2 questions"),
        ("answer in", "3f2a9c1e"),
        ("main at", "b" * 40),
        ("leftover", "worktree-bs-x-feed on main"),
    ],
)
def test_a_done_record_with_a_field_of_another_group_is_refused_naming_it(field, value):
    got = script.validate(done({field: value}))

    assert isinstance(got, str) and got.startswith(field + ":"), (
        "expected a refusal starting with %r, got %r" % (field + ":", got)
    )


@pytest.mark.parametrize("field", ["land", "branch", "at"])
def test_a_blocked_record_carrying_a_done_field_is_refused_naming_it(field):
    value = {"land": "feature bs-x", "branch": "worktree-bs-x-feed", "at": HEAD}[field]

    got = script.validate(blocked({field: value}))

    assert isinstance(got, str) and got.startswith(field + ":"), (
        "expected a refusal starting with %r, got %r" % (field + ":", got)
    )


@pytest.mark.parametrize("hash_", ["a" * 40, "0123456789abcdef" * 4])
def test_an_at_of_40_or_64_lowercase_hex_is_valid(hash_):
    assert script.validate(done({"at": hash_})) is None, "expected %r valid" % hash_


@pytest.mark.parametrize("hash_", ["a" * 39, "a" * 41, "a" * 63, "a" * 65, "A" * 40, "g" * 40, ""])
def test_an_at_of_any_other_form_is_refused_naming_at(hash_):
    got = script.validate(done({"at": hash_}))

    assert isinstance(got, str) and got.startswith("at:"), (
        "expected a refusal starting with at: for %r, got %r" % (hash_, got)
    )


@pytest.mark.parametrize(
    "field,value",
    [
        ("land", ""),
        ("land", "two\nlines"),
        ("land", " leading"),
        ("land", "trailing "),
        ("branch", ""),
        ("branch", "two\nlines"),
        ("branch", " leading"),
        ("branch", "trailing "),
    ],
)
def test_an_empty_multi_line_or_padded_land_or_branch_is_refused_naming_it(field, value):
    got = script.validate(done({field: value}))

    assert isinstance(got, str) and got.startswith(field + ":"), (
        "expected a refusal starting with %r for %r, got %r" % (field + ":", value, got)
    )


MAIN_AT = "9e8d7c6b5a49382716059483726150493827160a"


def landed(overrides=None):
    fields = {
        "title": "Refuse a late booking",
        "mode": "dispatcher",
        "session": "3f2a9c1e",
        "session pid": "4242",
        "standing": "landed",
        "state": "landed",
        "main at": MAIN_AT,
        "leftover": ["worktree-bs-x-feed", "/tmp/p/.claude/worktrees/retry"],
    }
    fields.update(overrides or {})
    return fields


def test_a_full_landed_record_is_valid():
    assert script.validate(landed()) is None, "expected the full landed set to be valid"


def test_a_landed_record_with_no_leftover_is_valid():
    fields = landed()
    del fields["leftover"]

    assert script.validate(fields) is None, "expected a landed record without leftover to be valid"


def test_a_landed_record_with_an_empty_leftover_list_is_valid():
    assert script.validate(landed({"leftover": []})) is None, "expected an empty leftover list to be valid"


def test_render_puts_main_at_after_asked_then_one_leftover_line_each_in_order():
    full = landed(
        {
            "version": "1",
            "unit": "bs-x",
            "project": "/tmp/p",
            "asked": "0",
            "leftover": ["worktree-b not on main", "worktree-a on main"],
        }
    )

    got = script.render(full)

    assert got.endswith(
        "state: landed\nasked: 0\nmain at: " + MAIN_AT + "\n"
        "leftover: worktree-b not on main\nleftover: worktree-a on main\n"
    ), "expected main at after asked, then the leftover lines in the order given, got %r" % got


def test_render_writes_no_leftover_line_for_an_empty_list():
    full = landed({"version": "1", "unit": "bs-x", "project": "/tmp/p", "asked": "0", "leftover": []})

    got = script.render(full)

    assert got.endswith("asked: 0\nmain at: " + MAIN_AT + "\n"), "expected no leftover line, got %r" % got


@pytest.mark.parametrize("field", ["title", "mode", "session", "session pid", "state", "main at"])
def test_a_landed_record_missing_a_required_field_is_refused_naming_it(field):
    fields = landed()
    del fields[field]

    got = script.validate(fields)

    assert isinstance(got, str) and got.startswith(field + ":"), (
        "expected a one-line message starting with %r, got %r" % (field + ":", got)
    )


@pytest.mark.parametrize("hash_", ["a" * 40, "0123456789abcdef" * 4])
def test_a_main_at_of_40_or_64_lowercase_hex_is_valid(hash_):
    assert script.validate(landed({"main at": hash_})) is None, "expected %r valid" % hash_


@pytest.mark.parametrize("hash_", ["a" * 39, "a" * 41, "a" * 63, "a" * 65, "A" * 40, "g" * 40, ""])
def test_a_main_at_of_any_other_form_is_refused_naming_main_at(hash_):
    got = script.validate(landed({"main at": hash_}))

    assert isinstance(got, str) and got.startswith("main at:"), (
        "expected a refusal starting with main at: for %r, got %r" % (hash_, got)
    )


@pytest.mark.parametrize("maker", [working, blocked, done])
@pytest.mark.parametrize(
    "field,value", [("main at", MAIN_AT), ("leftover", ["worktree-bs-x-feed"])]
)
def test_a_record_of_another_standing_carrying_a_landed_field_is_refused_naming_it(maker, field, value):
    got = script.validate(maker({field: value}))

    assert isinstance(got, str) and got.startswith(field + ":"), (
        "expected a refusal starting with %r, got %r" % (field + ":", got)
    )


@pytest.mark.parametrize(
    "field,value",
    [
        ("step", "build"),
        ("land", "feature bs-x"),
        ("branch", "worktree-bs-x-feed"),
        ("at", HEAD),
        ("waiting on", "human"),
        ("why", "2 questions"),
        ("answer in", "3f2a9c1e"),
    ],
)
def test_a_landed_record_with_a_field_of_another_group_is_refused_naming_it(field, value):
    got = script.validate(landed({field: value}))

    assert isinstance(got, str) and got.startswith(field + ":"), (
        "expected a refusal starting with %r, got %r" % (field + ":", got)
    )


@pytest.mark.parametrize("leftover", ["", "two\nlines", " leading", "trailing "])
def test_an_empty_multi_line_or_padded_leftover_is_refused_naming_leftover(leftover):
    got = script.validate(landed({"leftover": ["worktree-bs-x-feed", leftover]}))

    assert isinstance(got, str) and got.startswith("leftover:"), (
        "expected a refusal starting with leftover: for %r, got %r" % (leftover, got)
    )


def test_a_repeated_leftover_argument_is_collected_in_order():
    got = script.parse_arguments(["standing=landed", "leftover=b", "leftover=a"])

    assert got == ({"standing": "landed", "leftover": ["b", "a"]}, None), (
        "expected leftover collected into a list in the order given"
    )


def test_a_single_leftover_argument_is_a_list_of_one():
    got = script.parse_arguments(["leftover=a"])

    assert got == ({"leftover": ["a"]}, None), "expected a one-item list"


def test_any_other_field_given_twice_is_still_refused():
    fields, refusal = script.parse_arguments(["title=a", "title=b"])

    assert (fields, isinstance(refusal, str) and refusal.startswith("title:")) == (None, True), (
        "expected a refusal naming title, got %r" % (refusal,)
    )


@pytest.mark.parametrize(
    "on_main,want",
    [(True, "worktree-bs-x-feed on main"), (False, "worktree-bs-x-feed not on main")],
)
def test_a_leftover_line_says_whether_it_is_on_main(on_main, want):
    got = script.leftover_line("worktree-bs-x-feed", on_main)

    assert got == want, "expected %r" % want


def test_an_asked_add_of_zero_is_the_whole_number_zero():
    got = script.parse_asked_add("0")

    assert got == (0, None), "expected --asked-add 0 to parse as 0 with no refusal"


@pytest.mark.parametrize(
    "text,want",
    [
        ("1", 1),
        ("2", 2),
        ("12", 12),
    ],
)
def test_an_asked_add_that_is_a_whole_number_parses_to_it(text, want):
    got = script.parse_asked_add(text)

    assert got == (want, None), "expected %r to parse as %d" % (text, want)


@pytest.mark.parametrize("text", ["-1", "1.5", "x", "", " 1", "1 ", "+1", "1e2", "0x1", "-0"])
def test_an_asked_add_that_is_not_a_whole_number_of_zero_or_more_is_refused_naming_it(text):
    number, refusal = script.parse_asked_add(text)

    assert (number, isinstance(refusal, str) and "asked-add" in refusal and "\n" not in refusal) == (
        None,
        True,
    ), "expected a one-line refusal naming asked-add for %r, got %r" % (text, refusal)


@pytest.mark.parametrize(
    "previous,add,want",
    [
        ("version: 1\nasked: 2\nstep: x\n", 1, "3"),
        ("version: 1\nasked: 3\nstep: x\n", 0, "3"),
        ("version: 1\nasked: 0\nstep: x\n", 2, "2"),
        ("version: 1\nasked: 9\nstep: x\n", 1, "10"),
        (None, 2, "2"),
        (None, 0, "0"),
    ],
)
def test_the_next_asked_is_the_previous_records_asked_plus_the_add(previous, add, want):
    got = script.next_asked(previous, add)

    assert got == want, "expected asked %s from %r plus %d" % (want, previous, add)


@pytest.mark.parametrize(
    "previous",
    [
        "version: 1\nstep: x\n",
        "",
        "asked: \n",
        "asked: many\n",
        "asked: -1\n",
        "asked: 1.5\n",
        "not a record\n",
    ],
)
def test_a_previous_record_with_no_readable_asked_line_counts_as_zero(previous):
    got = script.next_asked(previous, 2)

    assert got == "2", "expected an unreadable asked in %r to count as 0 plus 2" % previous


def test_only_a_line_starting_asked_colon_space_is_the_asked_line():
    previous = "title: asked: 7\nwhy: asked: 8\nasked: 3\n"

    got = script.next_asked(previous, 1)

    assert got == "4", "expected the asked: line, not a field value holding it, to count"


@pytest.mark.parametrize(
    "text, want",
    [
        ("", ".dispatch/\n"),
        ("# note\n", ".dispatch/\n"),
        ("*.log", "\n.dispatch/\n"),
    ],
)
def test_ignore_line_to_append_starts_with_a_newline_only_when_the_text_lacks_one(text, want):
    got = script.ignore_line_to_append(text)

    assert got == want, "expected only the suffix to append to %r" % text


def test_append_ignore_line_adds_the_line_to_the_end_of_the_existing_file(tmp_path):
    exclude = tmp_path / "info" / "exclude"
    exclude.parent.mkdir()
    exclude.write_text("# keep\n")

    script.append_ignore_line(str(exclude))

    assert exclude.read_text() == "# keep\n.dispatch/\n", "expected .dispatch/ appended after the kept line"


def test_append_ignore_line_creates_a_missing_file_and_its_directories_with_just_the_line(tmp_path):
    exclude = tmp_path / "git" / "info" / "exclude"

    script.append_ignore_line(str(exclude))

    assert exclude.read_text() == ".dispatch/\n", "expected the missing file created holding only .dispatch/"


def test_append_ignore_line_never_opens_the_file_to_truncate_it(tmp_path, monkeypatch):
    exclude = tmp_path / "exclude"
    exclude.write_text("# keep\n")
    opened = []
    real_open = open

    def recording_open(path, mode="r", *args, **kwargs):
        opened.append((os.path.realpath(path), mode))
        return real_open(path, mode, *args, **kwargs)

    monkeypatch.setattr(script, "open", recording_open, raising=False)

    script.append_ignore_line(str(exclude))

    # append and rewrite leave the same end state, so only the mode shows which ran.
    truncating = [m for p, m in opened if p == os.path.realpath(exclude) and "w" in m]
    assert (truncating, exclude.read_text()) == (
        [],
        "# keep\n.dispatch/\n",
    ), "expected the file appended to, never opened for write"


CONTROL_SENTENCE = "must be one non-empty line with no control character, no leading or trailing space"


@pytest.mark.parametrize(
    "field,value",
    [
        ("title", "a\tb"),
        ("title", "a\rb"),
        ("title", "a\x85b"),
        ("title", "a\x7fb"),
        ("title", "a\x9fb"),
        ("title", "a\x1bb"),
        ("title", "a\u2028b"),
        ("title", "a\u2029b"),
        ("why", "a\tb"),
        ("state", "a\x00b"),
    ],
)
def test_a_value_with_a_control_character_is_refused_naming_the_field(field, value):
    got = script.validate(blocked({field: value}))

    assert isinstance(got, str) and got.startswith(field + ": " + CONTROL_SENTENCE), (
        "expected a refusal %r for %r, got %r" % (field + ": " + CONTROL_SENTENCE, value, got)
    )


def test_a_step_with_a_tab_is_refused_naming_step():
    got = script.validate(working({"step": "a\tb"}))

    assert isinstance(got, str) and got.startswith("step: " + CONTROL_SENTENCE), (
        "expected a refusal for a step with a tab, got %r" % got
    )


@pytest.mark.parametrize("field", ["land", "branch"])
def test_a_land_or_branch_with_a_tab_is_refused_naming_it(field):
    got = script.validate(done({field: "a\tb"}))

    assert isinstance(got, str) and got.startswith(field + ": " + CONTROL_SENTENCE), (
        "expected a refusal for %s with a tab, got %r" % (field, got)
    )


def test_an_answer_in_with_a_tab_is_refused_naming_answer_in():
    got = script.validate(blocked({"answer in": "3f2a9c1e\tx"}))

    assert isinstance(got, str) and got.startswith("answer in: " + CONTROL_SENTENCE), (
        "expected a refusal for an answer in with a tab, got %r" % got
    )


@pytest.mark.parametrize("leftover", ["a\rb", "a\u2028b"])
def test_a_leftover_with_a_control_character_is_refused_naming_leftover(leftover):
    got = script.validate(landed({"leftover": ["worktree-bs-x-feed", leftover]}))

    assert isinstance(got, str) and got.startswith("leftover: " + CONTROL_SENTENCE), (
        "expected a refusal for leftover %r, got %r" % (leftover, got)
    )


@pytest.mark.parametrize("unit", ["bs-x\t", "bs-x\x7f", "bs\x85x", "bs-x\u2028"])
def test_a_unit_id_with_a_control_character_is_refused_with_exit_2_naming_unit(unit, tmp_path, capsys):
    got = script.main([str(tmp_path / "ledger"), unit, "standing=working"])

    assert (got, capsys.readouterr().err.startswith("write-record: unit:")) == (2, True), (
        "expected exit 2 and a refusal naming unit for %r" % unit
    )


def session_file(directory, pid, content=None):
    path = directory / ("%d.json" % pid)
    path.write_text(json.dumps({"sessionId": "sid-%d" % pid}) if content is None else content)
    return path


def parents(mapping):
    return lambda pid: mapping.get(pid)


def test_find_session_pid_returns_the_first_pid_walking_up_that_has_a_file(tmp_path):
    session_file(tmp_path, 300)
    session_file(tmp_path, 200)

    got = script.find_session_pid(500, str(tmp_path), parents({500: 400, 400: 300, 300: 200, 200: 100}))

    assert got == 300, "expected the nearest ancestor with a session file, got %r" % got


def test_find_session_pid_counts_the_start_pid_itself(tmp_path):
    session_file(tmp_path, 500)
    session_file(tmp_path, 400)

    got = script.find_session_pid(500, str(tmp_path), parents({500: 400}))

    assert got == 500, "expected the start pid to win, got %r" % got


def test_find_session_pid_stops_before_pid_1_and_never_takes_its_file(tmp_path):
    session_file(tmp_path, 1)

    got = script.find_session_pid(500, str(tmp_path), parents({500: 400, 400: 1}))

    assert got is None, "expected None as 1.json is never taken, got %r" % got


def test_find_session_pid_stops_on_a_cycle(tmp_path):
    got = script.find_session_pid(500, str(tmp_path), parents({500: 400, 400: 500}))

    assert got is None, "expected None on a parent cycle, got %r" % got


def test_find_session_pid_stops_when_the_parent_is_unknown(tmp_path):
    session_file(tmp_path, 100)

    got = script.find_session_pid(500, str(tmp_path), parents({500: 400}))

    assert got is None, "expected None when parent_of returns None, got %r" % got


def test_find_session_pid_is_none_when_no_pid_has_a_file(tmp_path):
    got = script.find_session_pid(500, str(tmp_path), parents({500: 400, 400: 300, 300: 1}))

    assert got is None, "expected None with no session file, got %r" % got


def test_read_session_id_returns_the_string_session_id(tmp_path):
    path = session_file(tmp_path, 7, '{"sessionId": "abc", "other": 1}')

    assert script.read_session_id(str(path)) == "abc", "expected the sessionId string"


@pytest.mark.parametrize(
    "content",
    ["[1, 2]", '"abc"', "{}", '{"sessionId": 5}', '{"sessionId": null}', "not json", ""],
)
def test_read_session_id_is_none_for_a_file_without_a_string_session_id(content, tmp_path):
    path = session_file(tmp_path, 7, content)

    assert script.read_session_id(str(path)) is None, "expected None for content %r" % content


def test_read_session_id_is_none_for_an_unreadable_file(tmp_path):
    assert script.read_session_id(str(tmp_path / "missing.json")) is None, "expected None for a missing file"


def in_session_blocked_fields():
    fields = blocked()
    for name in ("session", "session pid", "answer in"):
        del fields[name]
    return fields


def test_fill_session_fields_fills_session_and_pid_as_strings_when_neither_is_given(tmp_path):
    session_file(tmp_path, 300, '{"sessionId": "abc"}')
    fields = working()
    del fields["session"], fields["session pid"]

    got = script.fill_session_fields(fields, str(tmp_path), 500, parents({500: 300}))

    assert (got, fields) == (None, working({"session": "abc", "session pid": "300"})), (
        "expected session and session pid filled as strings, got %r %r" % (got, fields)
    )


@pytest.mark.parametrize("given", ["session", "session pid"])
def test_fill_session_fields_refuses_one_of_the_pair_alone(given, tmp_path):
    fields = {given: "x", "standing": "working"}

    got = script.fill_session_fields(fields, str(tmp_path), 500, parents({}))

    assert got == "session: give session and session pid together or neither", "expected the pair refusal, got %r" % got


def test_fill_session_fields_leaves_both_given_untouched_and_looks_nothing_up(tmp_path):
    fields = working()

    def no_lookup(pid):
        raise AssertionError("parent_of must not be called")

    got = script.fill_session_fields(fields, str(tmp_path / "absent"), 500, no_lookup)

    assert (got, fields) == (None, working()), "expected fields untouched with no lookup, got %r %r" % (got, fields)


def test_fill_session_fields_refuses_naming_the_directory_when_no_file_is_found(tmp_path):
    fields = working()
    del fields["session"], fields["session pid"]

    got = script.fill_session_fields(fields, str(tmp_path), 500, parents({500: 400}))

    assert got == "session: no session file in %s for any parent process" % tmp_path, (
        "expected a refusal naming the sessions dir, got %r" % got
    )


def test_fill_session_fields_refuses_naming_the_file_when_it_has_no_session_id(tmp_path):
    path = session_file(tmp_path, 300, "{}")
    fields = in_session_blocked_fields()

    got = script.fill_session_fields(fields, str(tmp_path), 500, parents({500: 300}))

    assert got == "session: %s has no sessionId" % path, "expected a refusal naming the file, got %r" % got


def test_fill_session_fields_fills_answer_in_for_a_blocked_in_session_wait_on_the_human(tmp_path):
    session_file(tmp_path, 300, '{"sessionId": "abc"}')
    fields = in_session_blocked_fields()

    script.fill_session_fields(fields, str(tmp_path), 500, parents({500: 300}))

    assert fields == blocked({"session": "abc", "session pid": "300", "answer in": "abc"}), (
        "expected answer in to be the session id, got %r" % fields
    )


@pytest.mark.parametrize(
    "overrides",
    [
        {"mode": "dispatcher"},
        {"waiting on": "2026-12-18T14:45:00+01:00"},
        {"standing": "working"},
    ],
)
def test_fill_session_fields_leaves_answer_in_out_where_it_does_not_apply(overrides, tmp_path):
    session_file(tmp_path, 300, '{"sessionId": "abc"}')
    fields = in_session_blocked_fields()
    fields.update(overrides)

    script.fill_session_fields(fields, str(tmp_path), 500, parents({500: 300}))

    assert "answer in" not in fields, "expected no answer in for %r, got %r" % (overrides, fields)


def test_fill_session_fields_keeps_an_answer_in_that_was_given(tmp_path):
    session_file(tmp_path, 300, '{"sessionId": "abc"}')
    fields = in_session_blocked_fields()
    fields["answer in"] = "other"

    script.fill_session_fields(fields, str(tmp_path), 500, parents({500: 300}))

    assert fields["answer in"] == "other", "expected the given answer in kept, got %r" % fields


def waits_on_work(overrides=None):
    fields = blocked(
        {
            "state": "waiting on other work",
            "waiting on": "work",
            "why": "log first",
            "work": "bs-y",
        }
    )
    del fields["answer in"]
    fields.update(overrides or {})
    return fields


def waits_on_work_without(field):
    fields = waits_on_work()
    del fields[field]
    return fields


@pytest.mark.parametrize(
    "fields,refusal",
    [
        (waits_on_work_without("why"), "why: required and missing"),
        (
            waits_on_work({"work": "the log change"}),
            "work: must match [A-Za-z0-9][A-Za-z0-9._-]*, got 'the log change'",
        ),
        (
            waits_on_work({"work project": "../q"}),
            "work project: must be the absolute path of a git repository, got '../q'",
        ),
        (
            waits_on_work({"answer in": "3f2a9c1e"}),
            "answer in: not a field of a blocked record waiting on work",
        ),
        (blocked({"work": "bs-y"}), "work: not a field of a blocked record waiting on human"),
        (
            paused({"work project": "/tmp/p"}),
            "work project: not a field of a blocked record waiting on a time",
        ),
        (
            waits_on_work({"waiting on": "other"}),
            "waiting on: must be human, work or an ISO 8601 date and time with an offset "
            "such as 2026-12-18T14:45:00+01:00, got 'other'",
        ),
    ],
    ids=[
        "a wait on work without a why is refused naming why",
        "a work that is not in the form of a unit id is refused naming work",
        "a relative work project is refused naming work project",
        "a wait on work with an answer in is refused saying it waits on work",
        "a wait on the human with a work is refused saying it waits on human",
        "a wait on a time with a work project is refused saying it waits on a time",
        "a wait on anything else is refused naming waiting on",
    ],
)
def test_a_blocked_record_with_a_field_missing_wrong_or_of_another_wait_is_refused(fields, refusal):
    got = script.validate(fields)

    assert got == refusal, "expected the refusal %r, got %r" % (refusal, got)


@pytest.mark.parametrize(
    "fields,refusal",
    [
        ({"work": "bs-y", "why": "log first"}, None),
        ({}, "work: required and missing"),
        ({"work project": "/tmp/q"}, "work: required and missing"),
        ({"work": "bs-y", "title": "Feed"}, "title: not a field --check takes"),
        ({"work": "bs-y", "colour": "red"}, "colour: not a field --check takes"),
        ({"work": "bs-y", "work project": "/tmp/q/a\tb"}, "work project: " + CONTROL_SENTENCE),
        ({"work": "bs-y", "work project": "/tmp/q/sub "}, "work project: " + CONTROL_SENTENCE),
        ({"work": "bs-y", "why": "log\tfirst"}, "why: " + CONTROL_SENTENCE),
    ],
    ids=[
        "a why beside the work is accepted",
        "a check of nothing is refused naming work",
        "a work project without a work is refused naming work",
        "a field of the record that the check does not take is refused naming it",
        "a field the writer does not know is refused naming it",
        "a work project with a control character is refused",
        "a work project with an edge space is refused",
        "a why with a tab is refused naming why",
    ],
)
def test_a_check_takes_a_work_a_work_project_and_a_why_and_refuses_the_rest(fields, refusal):
    got = script.validate_check(fields)

    assert got == refusal, "expected %r from the check of %r, got %r" % (refusal, fields, got)


def test_render_puts_work_and_work_project_between_waiting_on_and_why():
    full = waits_on_work(
        {"version": "1", "unit": "bs-x", "project": "/tmp/p", "asked": "0", "work project": "/tmp/q"}
    )

    got = script.render(full)

    assert got.endswith(
        "state: waiting on other work\nasked: 0\n"
        "waiting on: work\nwork: bs-y\nwork project: /tmp/q\nwhy: log first\n"
    ), "expected waiting on, work, work project, why in that order and no answer in, got %r" % got


def at(hour, minute=0, second=0, microsecond=0):
    return datetime.datetime(2026, 12, 26, hour, minute, second, microsecond, tzinfo=datetime.timezone.utc)


def progress(overrides=None):
    group = {
        "stories": "4",
        "stories done": "1",
        "last step": "review round 2",
        "started": "2026-12-26T06:00:00Z",
        "timed to": "2026-12-26T08:00:00Z",
        "worked": "600",
        "waited": "120",
    }
    group.update(overrides or {})
    return group


def previous_record(overrides=None, without=()):
    """The text of a working record with the progress group, as the writer replaces it."""
    lines = {
        "version": "1",
        "unit": "bs-x",
        "title": "Refuse a late booking",
        "mode": "in-session",
        "project": "/tmp/p",
        "session": "3f2a9c1e",
        "session pid": "4242",
        "standing": "working",
        "state": "running",
        "asked": "0",
        **progress(),
        "step": "review round 2",
    }
    lines.update(overrides or {})
    return "".join("%s: %s\n" % (f, v) for f, v in lines.items() if f not in without)


NO_GROUP = tuple(progress()) + ("story times",)


def test_a_write_at_the_time_the_record_was_timed_to_keeps_its_group():
    got = script.next_progress(previous_record(), working(), at(8))

    assert got == (progress(), None), "expected the group carried over unchanged, got %r" % (got,)


def test_the_first_record_with_the_counts_starts_the_count():
    fields = working({"step": "bs-x.1", "stories": "4", "stories done": "0"})

    got = script.next_progress(None, fields, at(8))

    assert got == (
        {
            "stories": "4",
            "stories done": "0",
            "last step": "bs-x.1",
            "started": "2026-12-26T08:00:00Z",
            "timed to": "2026-12-26T08:00:00Z",
            "worked": "0",
            "waited": "0",
        },
        None,
    ), "expected a new count with no story times, got %r" % (got,)


def test_a_working_record_with_a_new_step_replaces_the_last_step():
    previous = previous_record({"last step": "bs-x.1"})

    got = script.next_progress(previous, working({"step": "bs-x.2"}), at(8))

    assert got == (progress({"last step": "bs-x.2"}), None), "expected last step bs-x.2, got %r" % (got,)


BLOCKED_ON_A_HUMAN = {"standing": "blocked", "waiting on": "human"}


@pytest.mark.parametrize(
    "previous,now,timed_to,worked,waited",
    [
        ({}, at(8, 40), "2026-12-26T08:40:00Z", "3000", "120"),
        (BLOCKED_ON_A_HUMAN, at(8, 40), "2026-12-26T08:40:00Z", "600", "2520"),
        (
            {"standing": "blocked", "waiting on": "2026-12-26T09:00:00Z"},
            at(8, 40),
            "2026-12-26T08:40:00Z",
            "600",
            "120",
        ),
        ({"standing": "blocked", "waiting on": "work"}, at(8, 40), "2026-12-26T08:40:00Z", "600", "120"),
        ({"standing": "done"}, at(8, 40), "2026-12-26T08:40:00Z", "600", "120"),
        ({"session pid": "4241"}, at(8, 40), "2026-12-26T08:40:00Z", "600", "120"),
        (dict(BLOCKED_ON_A_HUMAN, **{"session pid": "4241"}), at(8, 40), "2026-12-26T08:40:00Z", "600", "2520"),
        ({}, at(7, 59), "2026-12-26T07:59:00Z", "600", "120"),
        (BLOCKED_ON_A_HUMAN, at(7, 59), "2026-12-26T07:59:00Z", "600", "120"),
        ({}, at(8, 40, 0, 900000), "2026-12-26T08:40:00Z", "3000", "120"),
    ],
    ids=[
        "time spent working by the same session is work",
        "time blocked on a human is waiting",
        "time blocked on a time counts as neither",
        "time blocked on other work counts as neither",
        "time standing done counts as neither",
        "time after another session's working record counts as neither",
        "time another session's record waited on a human is waiting",
        "a clock behind a working record takes no work away",
        "a clock behind a waiting record takes no waiting away",
        "a part of a second is not counted",
    ],
)
def test_the_time_since_the_last_record_goes_to_what_it_stood_as(previous, now, timed_to, worked, waited):
    got = script.next_progress(previous_record(previous), working(), now)

    assert got == (progress({"timed to": timed_to, "worked": worked, "waited": waited}), None), (
        "expected worked %s and waited %s, got %r" % (worked, waited, got)
    )


@pytest.mark.parametrize(
    "offset,now,written",
    [
        (10, at(20), "2026-12-26T20:00:00Z"),
        (-10, at(2), "2026-12-26T02:00:00Z"),
    ],
    ids=["a time from a zone east, a day ahead there, is written in UTC",
         "a time from a zone west, a day behind there, is written in UTC"],
)
def test_the_times_of_the_group_are_written_in_utc(offset, now, written):
    zone = datetime.timezone(datetime.timedelta(hours=offset))
    fields = working({"stories": "4", "stories done": "0"})

    got = script.next_progress(None, fields, now.astimezone(zone))

    want = progress({"stories done": "0", "started": written, "timed to": written, "worked": "0", "waited": "0"})
    assert got == (want, None), "expected both times in UTC, got %r" % (got,)


def timed(times):
    return {} if times is None else {"story times": times}


@pytest.mark.parametrize(
    "before,times_before,after,worked,times_after",
    [
        ("0", None, "0", "3600", None),
        ("0", None, "1", "3600", "3600"),
        ("1", "3600", "2", "6000", "3600 2400"),
        ("1", "3600", "1", "6000", "3600"),
        ("0", None, "2", "3601", "1800 1800"),
        ("2", "3600 2400", "1", "7000", "3600 2400"),
        ("2", "1800 1800", "3", "5000", "1800 1800 1400"),
        ("2", None, "3", "900", "900"),
        ("3", None, "4", "900", "900"),
    ],
    ids=[
        "no story finished, so none is timed",
        "the first finished story gets all the work time",
        "a second story gets the work time since the first",
        "a write with no newly finished story keeps the times",
        "two stories finishing together share the time, rounded down",
        "a count that goes down keeps the times",
        "seconds left over from rounding go to the next story",
        "a story finishing after untimed ones is the only one timed",
        "the last story of the feature is timed",
    ],
)
def test_a_finished_story_gets_the_work_time_not_yet_in_story_times(
    before, times_before, after, worked, times_after
):
    previous = previous_record(
        dict(
            timed(times_before),
            **{"stories done": before, "timed to": "2026-12-26T07:50:00Z", "worked": str(int(worked) - 600)},
        )
    )

    got = script.next_progress(previous, working({"stories done": after}), at(8))

    want = progress(dict(timed(times_after), **{"stories done": after, "worked": worked}))
    assert got == (want, None), "expected story times %r, got %r" % (times_after, got)


@pytest.mark.parametrize(
    "previous,group,fields",
    [
        ({}, {"story times": "3600"}, blocked()),
        ({"standing": "blocked", "waiting on": "work"}, {"story times": "3600"}, done()),
        ({}, {"stories done": "4", "worked": "6000", "story times": "1500 1500 1500 1500"}, done()),
    ],
    ids=[
        "a working record written blocked",
        "a blocked record written done",
        "a record with every story done written done",
    ],
)
def test_a_write_that_names_no_counts_keeps_the_counts_last_step_and_story_times(previous, group, fields):
    carried = dict(group, **{"last step": "bs-x.2"})
    record = previous_record(dict(previous, **carried))

    got = script.next_progress(record, fields, at(8))

    assert got == (progress(carried), None), "expected the group carried over, got %r" % (got,)


@pytest.mark.parametrize(
    "passed,group",
    [
        ({"stories": "5"}, {"stories": "5", "story times": "600"}),
        ({"stories done": "2"}, {"stories done": "2", "story times": "600 0"}),
    ],
    ids=["stories alone keeps stories done", "stories done alone keeps stories"],
)
def test_a_write_that_names_one_count_keeps_the_other(passed, group):
    previous = previous_record({"story times": "600"})

    got = script.next_progress(previous, working(passed), at(8))

    assert got == (progress(group), None), "expected the other count kept, got %r" % (got,)


BROKEN_GROUPS = {
    "a value that is no number": previous_record({"story times": "600", "worked": "ten"}),
    "no timed to line": previous_record({"story times": "600"}, without=("timed to",)),
    "a started that is no time": previous_record({"story times": "600", "started": "yesterday"}),
    "a story time that is no number": previous_record({"story times": "600 x"}),
    "more stories done than stories": previous_record({"story times": "600", "stories done": "5"}),
    "a timed to that is no time": previous_record({"story times": "600", "timed to": "yesterday"}),
}


@pytest.mark.parametrize(
    "previous",
    [previous_record(without=NO_GROUP), *BROKEN_GROUPS.values()],
    ids=["no progress group", *BROKEN_GROUPS],
)
def test_a_record_with_no_readable_group_starts_the_count_afresh(previous):
    fields = working({"stories": "4", "stories done": "2"})

    got = script.next_progress(previous, fields, at(8))

    want = progress(
        {"stories done": "2", "started": "2026-12-26T08:00:00Z", "worked": "0", "waited": "0"}
    )
    assert got == (want, None), "expected a new count, got %r" % (got,)


@pytest.mark.parametrize(
    "fields",
    [blocked({"stories": "4", "stories done": "0"}), done({"stories": "4", "stories done": "0"})],
    ids=["blocked", "done"],
)
def test_a_first_record_that_is_not_working_has_no_last_step(fields):
    got = script.next_progress(previous_record(without=NO_GROUP), fields, at(8))

    assert got == (
        {
            "stories": "4",
            "stories done": "0",
            "started": "2026-12-26T08:00:00Z",
            "timed to": "2026-12-26T08:00:00Z",
            "worked": "0",
            "waited": "0",
        },
        None,
    ), "expected no last step, whatever step the record before had, got %r" % (got,)


@pytest.mark.parametrize(
    "previous,fields",
    [
        (None, working()),
        (previous_record(without=NO_GROUP), working()),
        (BROKEN_GROUPS["a value that is no number"], working()),
        (previous_record(), landed()),
    ],
    ids=[
        "no counts and no record before",
        "no counts over a record with no group",
        "no counts over a record with a group that cannot be read",
        "a landed record over a record with a group",
    ],
)
def test_a_record_that_is_to_have_no_group_gets_none(previous, fields):
    got = script.next_progress(previous, fields, at(8))

    assert got == ({}, None), "expected no progress group and no refusal, got %r" % (got,)


@pytest.mark.parametrize(
    "previous,passed,named",
    [
        (previous_record(without=NO_GROUP), {"stories": "4"}, "stories done"),
        (previous_record(without=NO_GROUP), {"stories done": "0"}, "stories"),
        (previous_record(without=NO_GROUP), {"stories": "4", "stories done": "5"}, "stories done"),
        (previous_record(), {"stories done": "5"}, "stories done"),
        (previous_record({"stories done": "2"}), {"stories": "1"}, "stories"),
        (BROKEN_GROUPS["a value that is no number"], {"stories": "4"}, "stories done"),
    ],
    ids=[
        "stories alone with no group is refused naming stories done",
        "stories done alone with no group is refused naming stories",
        "more done than stories, both passed, is refused naming stories done",
        "more done than the record's stories is refused naming stories done",
        "fewer stories than the record's done is refused naming stories",
        "one count over a group that cannot be read is refused naming the other",
    ],
)
def test_counts_that_do_not_fit_the_record_are_refused(previous, passed, named):
    group, refusal = script.next_progress(previous, working(passed), at(8))

    assert str(refusal).startswith(named + ":") and "\n" not in refusal, (
        "expected a one-line refusal naming %s, got %r %r" % (named, group, refusal)
    )


@pytest.mark.parametrize(
    "fields",
    [
        working({"stories": "1", "stories done": "0"}),
        blocked({"stories": "1", "stories done": "0"}),
        done({"stories": "1", "stories done": "0"}),
        working({"stories": "9999", "stories done": "9999"}),
    ],
    ids=[
        "a working record takes the two counts",
        "a blocked record takes the two counts",
        "a done record takes the two counts",
        "counts of four digits are taken",
    ],
)
def test_a_working_blocked_or_done_record_takes_the_two_counts(fields):
    got = script.validate(fields)

    assert got is None, "expected the counts to be valid, got %r" % got


@pytest.mark.parametrize(
    "fields,named",
    [
        (working({"stories": "0", "stories done": "0"}), "stories"),
        (working({"stories": "four", "stories done": "0"}), "stories"),
        (working({"stories": "4", "stories done": "-1"}), "stories done"),
        (landed({"stories": "4", "stories done": "4"}), "stories"),
        (working({"worked": "60"}), "worked"),
        (working({"stories": "10000", "stories done": "0"}), "stories"),
        (working({"stories": "4", "stories done": "10000"}), "stories done"),
        (working({"stories": "1" * 5000, "stories done": "0"}), "stories"),
    ],
    ids=[
        "no stories at all",
        "a stories that is no number",
        "a negative stories done",
        "counts on a landed record",
        "a time the writer works out",
        "a stories of five digits",
        "a stories done of five digits",
        "a stories of thousands of digits",
    ],
)
def test_a_count_of_the_wrong_form_or_place_is_refused_naming_it(fields, named):
    got = script.validate(fields)

    assert str(got).startswith(named + ":"), (
        "expected a refusal of %s, got %r" % (named, got)
    )


def test_render_puts_the_group_between_asked_and_step():
    full = working({"version": "1", "unit": "bs-x", "project": "/tmp/p", "asked": "0", **progress()})

    got = script.render(full)

    assert got.endswith(
        "state: running\n"
        "asked: 0\n"
        "stories: 4\n"
        "stories done: 1\n"
        "last step: review round 2\n"
        "started: 2026-12-26T06:00:00Z\n"
        "timed to: 2026-12-26T08:00:00Z\n"
        "worked: 600\n"
        "waited: 120\n"
        "step: review round 2\n"
    ), "expected the group's lines in order after asked, got %r" % got


def test_render_puts_story_times_last_in_the_group_and_before_the_standings_fields():
    full = done(
        {"version": "1", "unit": "bs-x", "project": "/tmp/p", "asked": "0", **progress({"story times": "3600 2400"})}
    )

    got = script.render(full)

    assert got.endswith("waited: 120\nstory times: 3600 2400\nland: feature bs-x\nbranch: worktree-bs-x-feed\nat: %s\n" % HEAD), (
        "expected story times after waited and before land, got %r" % got
    )
