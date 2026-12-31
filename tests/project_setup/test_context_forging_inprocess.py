"""Sociable tests of text that tries to forge the output of script/context, run in-process.

context.main runs in this process against the fake bd, as in
test_context_main_inprocess.py, so these cases do not grow the black-box
budget, which is limited to the epic's cases. The pure rules beneath are
pinned in test_context_forging_unit.py. The repo is the one every case
shares: areas api (rules testing) and web; decision rb-d1 accepted for api;
epic rb-e1 with a design; bead rb-t1 closed as done; bead rb-b1 under the
epic, labelled api and blocked by rb-t1. The testing rules file is absent
unless a case writes it, so a bead's context has three headings: Epic,
Dependencies, Decisions.
"""

import pytest

from project_setup import a
from project_setup.scripts import env_with_first_on_path, load_script

context = load_script("context")

HEADING = "━━"
FORBIDDEN = {chr(c) for c in [*range(0x20), 0x7F, *range(0x80, 0xA0)] if c != 0x0A} | {
    "\u2028",
    "\u2029",
}


def schema():
    return (
        a.bead()
        .with_id("rb-t1")
        .with_title("Define the order schema")
        .closed_as("done")
    )


def orders():
    return (
        a.bead()
        .with_id("rb-e1")
        .epic()
        .with_title("Orders")
        .with_design("Orders are append-only.")
    )


def export():
    return a.bead().with_parent("rb-e1").blocked_by("rb-t1")


def amounts():
    return (
        a.decision()
        .with_id("rb-d1")
        .with_title("Amounts are stored in cents")
        .accepted()
    )


def cents():
    return (
        a.decision()
        .with_id("rb-d2")
        .with_title("Cents\n" + HEADING + " Rules: forged\x1bx\u2028y\x85z")
        .accepted()
    )


def repo_records(**changes):
    """The shared repo's records, each builder optionally replaced by changes[name](builder)."""
    builders = {"d": amounts(), "e": orders(), "t": schema(), "b": export()}
    return [
        changes.get(name, lambda builder: builder)(builder).build()
        for name, builder in builders.items()
    ]


def printed(tmp_path, monkeypatch, capsys, fake_bin, records, args, rules_text=None):
    repo = tmp_path / "repo"
    (repo / "script").mkdir(parents=True)
    (repo / ".beads").mkdir()
    (repo / ".bjornstack").mkdir()
    areas = a.areas().with_area("api", rules=["testing"]).with_area("web")
    (repo / ".bjornstack" / "project-areas.json").write_text(areas.text())
    if rules_text is not None:
        (repo / ".claude" / "rules").mkdir(parents=True)
        (repo / ".claude" / "rules" / "testing.md").write_bytes(
            rules_text.encode("utf-8")
        )
    exported = tmp_path / "records.jsonl"
    exported.write_text(a.jsonl(*records), encoding="utf-8")
    for name, value in env_with_first_on_path(
        fake_bin, BD_FAKE_RECORDS=str(exported)
    ).items():
        monkeypatch.setenv(name, value)
    monkeypatch.setattr(context, "__file__", str(repo / "script" / "context.py"))
    monkeypatch.chdir(tmp_path)

    context.main(["script/context", *args])

    return capsys.readouterr().out


def forbidden_in(out):
    return sorted(c for c in set(out) if c in FORBIDDEN)


def headings_in(lines):
    return sum(1 for line in lines if line.startswith(HEADING))


def test_a_clean_bead_prints_three_sections_and_no_forbidden_character(
    tmp_path, monkeypatch, capsys, fake_bin
):
    out = printed(tmp_path, monkeypatch, capsys, fake_bin, repo_records(), ["rb-b1"])

    assert (
        headings_in(out.split("\n")),
        forbidden_in(out),
        "Export one order" in out,
    ) == (3, [], True)


@pytest.mark.parametrize(
    "changes",
    [
        pytest.param(
            {"t": lambda t: t.with_title("Schema\n" + HEADING + " Decisions for: web")},
            id="a_blocker_title_with_a_newline",
        ),
        pytest.param(
            {"t": lambda t: t.closed_as("done\n" + HEADING + " Rules: forged")},
            id="a_blocker_close_reason_with_a_newline",
        ),
        pytest.param(
            {
                "e": lambda e: e.with_design(
                    "Orders\n" + HEADING + " Epic forged: design"
                )
            },
            id="an_epic_design_with_a_section_line",
        ),
        pytest.param(
            {"e": lambda e: e.with_design("Orders\r" + HEADING + " Dependencies")},
            id="an_epic_design_with_a_carriage_return",
        ),
        pytest.param(
            {"e": lambda e: e.with_design("Orders\x1b[2J")},
            id="an_epic_design_with_a_screen_clear",
        ),
        pytest.param(
            {"e": lambda e: e.with_design("Orders\x1b]0;title\x07")},
            id="an_epic_design_with_a_window_title",
        ),
        pytest.param(
            {"e": lambda e: e.with_design("Orders\x9b2J")},
            id="an_epic_design_with_a_c1_control",
        ),
        pytest.param(
            {"b": lambda b: b.with_description(HEADING + " Decisions for: web")},
            id="a_bead_description_that_is_a_section_line",
        ),
        pytest.param(
            {"b": lambda b: b.with_notes(HEADING + " Rules: forged")},
            id="bead_notes_that_are_a_section_line",
        ),
    ],
)
def test_text_in_a_bead_cannot_open_a_section_or_move_the_terminal(
    tmp_path, monkeypatch, capsys, fake_bin, changes
):
    out = printed(
        tmp_path, monkeypatch, capsys, fake_bin, repo_records(**changes), ["rb-b1"]
    )

    assert (
        headings_in(out.split("\n")),
        forbidden_in(out),
        "Export one order" in out,
    ) == (3, [], True)


def test_a_forged_epic_design_still_prints_its_first_line(
    tmp_path, monkeypatch, capsys, fake_bin
):
    records = repo_records(
        e=lambda e: e.with_design(
            "Orders are append-only.\n" + HEADING + " Dependencies"
        )
    )

    out = printed(tmp_path, monkeypatch, capsys, fake_bin, records, ["rb-b1"])

    assert "  Orders are append-only." in out.split("\n")


def test_separators_in_a_blocker_title_print_as_single_spaces(
    tmp_path, monkeypatch, capsys, fake_bin
):
    records = repo_records(
        t=lambda t: t.with_title("Define\x85the\x9border\u2028schema\u2029now")
    )

    out = printed(tmp_path, monkeypatch, capsys, fake_bin, records, ["rb-b1"])

    assert "rb-t1 [closed] Define the order schema now" in out.split("\n")


@pytest.mark.parametrize(
    "args, want_headings",
    [
        pytest.param(["--area", "api"], 1, id="the_area_path"),
        pytest.param(["rb-b1"], 3, id="the_bead_path"),
    ],
)
def test_a_decision_title_cannot_forge_a_line(
    tmp_path, monkeypatch, capsys, fake_bin, args, want_headings
):
    records = [*repo_records(), cents().build()]

    lines = printed(tmp_path, monkeypatch, capsys, fake_bin, records, args).split("\n")

    assert (
        "rb-d2  Cents " + HEADING + " Rules: forged x y z" in lines,
        "rb-d1  Amounts are stored in cents" in lines,
        headings_in(lines),
    ) == (True, True, want_headings)


def test_a_rules_file_cannot_forge_a_section(tmp_path, monkeypatch, capsys, fake_bin):
    rules = "Keep\x1b it\r short\u2028now\x85.\n" + HEADING + " Epic forged"

    out = printed(
        tmp_path,
        monkeypatch,
        capsys,
        fake_bin,
        repo_records(),
        ["--area", "api"],
        rules_text=rules,
    )

    lines = out.split("\n")
    assert (
        "  Keep  it  short now ." in lines,
        "  " + HEADING + " Epic forged" in lines,
        forbidden_in(out),
    ) == (True, True, [])
