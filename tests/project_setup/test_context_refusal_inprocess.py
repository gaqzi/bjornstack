"""Sociable tests of the calls script/context refuses, run in-process.

context.main runs in this process against the fake bd, so the proof that a
refused call reads and claims nothing needs no real entry point. The rule
that decides what is refused is pinned in test_context_call_unit.py; here
each outline row shows the exit, stderr, stdout and that no bead moved.
"""

import json

import pytest

from project_setup import a
from project_setup.scripts import env_with_first_on_path, load_script

context = load_script("context")

USAGE = (
    "usage: script/context <id> [--claim]\n"
    "       script/context --area <area>[,<area>...]\n"
)

TWO_BEADS = (
    a.bead().with_id("rb-b1").with_title("Export one order").with_labels("area:api"),
    a.bead().with_id("rb-c1").with_title("Show one order").with_labels("area:api"),
)

API_WEB_AREAS = a.areas_file("api", "web")


def two_beads_in_a_repo(tmp_path, monkeypatch, fake_bin, areas_text=API_WEB_AREAS):
    repo = tmp_path / "repo"
    (repo / "script").mkdir(parents=True)
    (repo / ".beads").mkdir()
    (repo / ".bjornstack").mkdir()
    if areas_text is not None:
        (repo / ".bjornstack" / "project-areas.json").write_text(areas_text)
    records = tmp_path / "records.jsonl"
    records.write_text(a.jsonl(*(bead.build() for bead in TWO_BEADS)), encoding="utf-8")
    for name, value in env_with_first_on_path(
        fake_bin, BD_FAKE_RECORDS=str(records)
    ).items():
        monkeypatch.setenv(name, value)
    monkeypatch.setenv("BD_FAKE_FAIL", "bd was called")
    monkeypatch.setattr(context, "__file__", str(repo / "script" / "context.py"))
    monkeypatch.chdir(tmp_path)
    return records


def statuses(records):
    return [json.loads(line)["status"] for line in records.read_text().splitlines()]


def refused(args):
    with pytest.raises(SystemExit) as exited:
        context.main(["script/context", *args])
    return exited.value.code


REFUSED_CALLS = [
    (
        "an unknown flag and a claim",
        ["--claim", "--watch", "rb-b1"],
        "script/context: unknown flag: --watch\n",
    ),
    (
        "two ids and a claim",
        ["rb-b1", "rb-c1", "--claim"],
        "script/context: more than one id: rb-b1 rb-c1\n",
    ),
    (
        "an id then an empty argument",
        ["rb-b1", ""],
        "script/context: more than one id: rb-b1 \n",
    ),
    (
        "an id, a claim, then an empty argument",
        ["rb-b1", "--claim", ""],
        "script/context: more than one id: rb-b1 \n",
    ),
    ("two empty arguments", ["", ""], ""),
    ("a claim alone", ["--claim"], ""),
    ("no arguments", [], ""),
    ("--area without an area", ["--area"], ""),
    ("--area with an empty area", ["--area", ""], ""),
    ("--area with an id", ["--area", "api", "rb-b1"], ""),
    ("--area with a claim", ["--area", "api", "--claim"], ""),
]


@pytest.mark.parametrize(
    "name, args, named", REFUSED_CALLS, ids=[c[0] for c in REFUSED_CALLS]
)
def test_a_call_that_cannot_be_read_exits_2_with_the_usage_reads_nothing_and_leaves_both_beads_open(
    tmp_path, monkeypatch, capsys, fake_bin, name, args, named
):
    records = two_beads_in_a_repo(tmp_path, monkeypatch, fake_bin)

    code = refused(args)

    captured = capsys.readouterr()
    assert (code, captured.err, captured.out, statuses(records)) == (
        2,
        named + USAGE,
        "",
        ["open", "open"],
    )


def test_a_refused_call_prints_only_the_usage_when_the_areas_file_is_missing(
    tmp_path, monkeypatch, capsys, fake_bin
):
    two_beads_in_a_repo(tmp_path, monkeypatch, fake_bin, areas_text=None)

    refused(["--claim"])

    assert capsys.readouterr().err == USAGE
