"""Solitary unit tests of the pure rules behind script/local/context.py.

The local module is stood in for by a types.SimpleNamespace (or None for no
module): knobs_of reads its attributes and touches nothing else. knobs_of
turns a module into the three settings, as a Knobs of booleans and a path;
current_decisions, render_epic_section and render_rules_sections take the
setting as an argument that defaults to today's behaviour; exit_code_of turns
what context_after returned into the exit code. The reading of the file and
the calling of the hook are proved in test_context_local_inprocess.py and
test_context_local_blackbox.py.
"""

import os
from pathlib import Path
from types import SimpleNamespace

import pytest

from project_setup import a
from project_setup.scripts import load_script

context = load_script("context")


def knobs(**overrides):
    return context.Knobs(
        **{
            "all_decisions": False,
            "rules_dir": os.path.join(".claude", "rules"),
            "epic_design": True,
            **overrides,
        }
    )


def test_no_local_module_leaves_every_knob_at_its_default():
    assert context.knobs_of(None) == knobs()


def test_a_local_module_setting_nothing_leaves_every_knob_at_its_default():
    assert context.knobs_of(SimpleNamespace()) == knobs()


@pytest.mark.parametrize(
    "attribute, value, want",
    [
        pytest.param(
            "CONTEXT_ALL_DECISIONS",
            1,
            {"all_decisions": True},
            id="all_decisions_set_to_1",
        ),
        pytest.param(
            "CONTEXT_ALL_DECISIONS",
            True,
            {"all_decisions": True},
            id="all_decisions_set_to_true",
        ),
        pytest.param(
            "CONTEXT_ALL_DECISIONS", 0, {}, id="all_decisions_set_to_0_stays_off"
        ),
        pytest.param(
            "CONTEXT_ALL_DECISIONS",
            "",
            {},
            id="all_decisions_set_to_an_empty_string_stays_off",
        ),
        pytest.param(
            "CONTEXT_EPIC_DESIGN", 0, {"epic_design": False}, id="epic_design_set_to_0"
        ),
        pytest.param(
            "CONTEXT_EPIC_DESIGN",
            "",
            {"epic_design": False},
            id="epic_design_set_to_an_empty_string",
        ),
        pytest.param(
            "CONTEXT_EPIC_DESIGN",
            False,
            {"epic_design": False},
            id="epic_design_set_to_false",
        ),
        pytest.param("CONTEXT_EPIC_DESIGN", 1, {}, id="epic_design_set_to_1_stays_on"),
        pytest.param(
            "CONTEXT_RULES_DIR",
            ".claude/agent-rules",
            {"rules_dir": ".claude/agent-rules"},
            id="rules_dir_set_to_another_directory",
        ),
        pytest.param(
            "CONTEXT_RULES_DIR",
            Path(".claude/agent-rules"),
            {"rules_dir": ".claude/agent-rules"},
            id="rules_dir_set_to_a_pathlib_path_works_like_its_string",
        ),
        pytest.param("CONTEXT_RULES_DIR", 0, {}, id="rules_dir_set_to_0_stays_default"),
        pytest.param(
            "CONTEXT_RULES_DIR",
            "",
            {},
            id="rules_dir_set_to_an_empty_string_stays_default",
        ),
        pytest.param(
            "CONTEXT_RULES_DIR", None, {}, id="rules_dir_set_to_none_stays_default"
        ),
    ],
)
def test_a_local_module_setting_one_knob_changes_that_knob_alone(
    attribute, value, want
):
    assert context.knobs_of(SimpleNamespace(**{attribute: value})) == knobs(**want)


def decision_of_web(id, title):
    return a.decision().with_id(id).with_title(title).with_labels("area:web")


RECORDS = [
    decision_of_web("rb-d3", "Pages render on the server").accepted().build(),
    a.decision()
    .with_id("rb-d1")
    .with_title("Handlers return typed errors")
    .accepted()
    .build(),
    decision_of_web("rb-d4", "Pages are cached").closed_as("rejected").build(),
]


def titles(decisions):
    return [d["title"] for d in decisions]


def test_current_decisions_of_the_given_areas_are_only_those_of_the_given_areas():
    assert titles(context.current_decisions(RECORDS, ["api"])) == [
        "Handlers return typed errors"
    ]


def test_current_decisions_of_every_area_are_the_current_decisions_of_all_areas_sorted_by_id():
    got = context.current_decisions(RECORDS, ["api"], every_area=True)

    assert titles(got) == ["Handlers return typed errors", "Pages render on the server"]


def test_current_decisions_of_every_area_still_leave_out_a_decision_that_is_superseded():
    superseded = (
        decision_of_web("rb-d5", "Pages render in the browser")
        .accepted()
        .superseded_by("rb-d3")
    )

    got = context.current_decisions(
        [*RECORDS, superseded.build()], ["api"], every_area=True
    )

    assert titles(got) == ["Handlers return typed errors", "Pages render on the server"]


EPIC = (
    a.bead()
    .with_id("rb-e1")
    .epic()
    .with_title("Orders")
    .with_design("Orders are append-only.")
    .build()
)
UNDER_EPIC = a.bead().with_parent("rb-e1").build()


def test_the_epic_section_of_a_bead_under_an_epic_holds_the_epics_design():
    assert context.render_epic_section(UNDER_EPIC, [UNDER_EPIC, EPIC]) == (
        "\n━━ Epic rb-e1: design\n\n  Orders are append-only.\n"
    )


def test_the_epic_section_with_the_design_switched_off_is_empty():
    assert (
        context.render_epic_section(UNDER_EPIC, [UNDER_EPIC, EPIC], with_design=False)
        == ""
    )


def rules_file_in(tmp_path, monkeypatch, directory, name, text):
    monkeypatch.chdir(tmp_path)
    (tmp_path / directory).mkdir(parents=True)
    (tmp_path / directory / f"{name}.md").write_text(text)


AGENT_RULES = os.path.join(".claude", "agent-rules")


def test_the_rules_are_read_from_the_default_directory_when_none_is_given(
    tmp_path, monkeypatch
):
    rules_file_in(
        tmp_path, monkeypatch, ".claude/rules", "api", "Default rules text.\n"
    )

    assert (
        context.render_rules_sections(["api"])
        == "\n━━ Rules: api\n\n  Default rules text.\n"
    )


def test_the_rules_are_read_from_the_given_directory(tmp_path, monkeypatch):
    rules_file_in(
        tmp_path,
        monkeypatch,
        ".claude/agent-rules",
        "api",
        "Call the API through the client.\n",
    )

    got = context.render_rules_sections(["api"], rules_dir=AGENT_RULES)

    assert got == "\n━━ Rules: api\n\n  Call the API through the client.\n"


def test_the_rules_of_the_default_directory_are_not_read_when_another_directory_is_given(
    tmp_path, monkeypatch
):
    rules_file_in(
        tmp_path, monkeypatch, ".claude/rules", "api", "Default rules text.\n"
    )

    assert context.render_rules_sections(["api"], rules_dir=AGENT_RULES) == ""


def test_a_rules_file_that_is_a_link_in_the_given_directory_is_skipped(
    tmp_path, monkeypatch
):
    rules_file_in(
        tmp_path, monkeypatch, ".claude/agent-rules", "real", "Linked text.\n"
    )
    (tmp_path / ".claude" / "agent-rules" / "api.md").symlink_to("real.md")

    assert context.render_rules_sections(["api"], rules_dir=AGENT_RULES) == ""


def test_the_rules_are_skipped_for_a_directory_below_a_linked_ancestor(
    tmp_path, monkeypatch
):
    monkeypatch.chdir(tmp_path)
    (tmp_path / "real" / "rules").mkdir(parents=True)
    (tmp_path / "real" / "rules" / "api.md").write_text("Linked text.\n")
    (tmp_path / "agent").symlink_to(tmp_path / "real")

    assert (
        context.render_rules_sections(["api"], rules_dir=os.path.join("agent", "rules"))
        == ""
    )


@pytest.mark.parametrize(
    "value",
    [
        pytest.param("/outside/rules", id="an absolute directory"),
        pytest.param("/", id="the root"),
        pytest.param("..", id="the parent alone"),
        pytest.param("../outside", id="a leading parent component"),
        pytest.param("rules/../other", id="a parent component in the middle"),
        pytest.param("rules/..", id="a trailing parent component"),
        pytest.param(Path("/outside/rules"), id="an absolute path object"),
    ],
)
def test_a_rules_directory_that_is_absolute_or_has_a_parent_component_is_refused(value):
    with pytest.raises(context.BadRulesDir):
        context.rules_dir_of(value)


def test_the_refusal_of_a_rules_directory_names_the_value():
    with pytest.raises(context.BadRulesDir, match="/outside/rules"):
        context.rules_dir_of("/outside/rules")


@pytest.mark.parametrize(
    "value",
    [
        pytest.param("..rules", id="a name starting with two dots"),
        pytest.param("rules..", id="a name ending with two dots"),
        pytest.param("a/..b/c", id="a name with two dots inside a nested path"),
        pytest.param(".claude/agent-rules", id="a relative nested directory"),
    ],
)
def test_a_relative_rules_directory_without_a_parent_component_is_kept_as_given(value):
    assert context.rules_dir_of(value) == value


RECORD = a.bead().with_labels("area:api", "area:web", "area:billing").build()
AREAS_MAP = (
    a.areas()
    .with_area("api", loads=["core", "nowhere"])
    .with_area("core")
    .with_area("web")
    .build()
)


@pytest.mark.parametrize(
    "areas_map, want",
    [
        pytest.param(None, [], id="an unreadable areas file decides on no area"),
        pytest.param({}, [], id="an areas file listing nothing"),
        pytest.param(
            AREAS_MAP,
            ["api", "core", "web"],
            id="listed labels with their loads, sorted and unique",
        ),
    ],
)
def test_deciding_areas(areas_map, want):
    assert context.deciding_areas(RECORD, areas_map) == want


@pytest.mark.parametrize(
    "returned, want",
    [
        pytest.param(None, 0, id="a_hook_returning_nothing_exits_0"),
        pytest.param(3, 3, id="a_hook_returning_3_exits_3"),
        pytest.param(0, 0, id="a_hook_returning_0_exits_0"),
    ],
)
def test_the_exit_code_is_what_the_hook_returned_and_0_when_it_returned_nothing(
    returned, want
):
    assert context.exit_code_of(returned) == want


def test_a_hook_annotating_a_parameter_with_an_undefined_name_raises_name_error(
    tmp_path, monkeypatch
):
    # Python 3.9 to 3.13 raise at load, 3.14 and later when the annotations
    # are read; with context's `from __future__ import annotations` leaked
    # into the hook, neither raises.
    monkeypatch.chdir(tmp_path)
    (tmp_path / "script" / "local").mkdir(parents=True)
    (tmp_path / "script" / "local" / "context.py").write_text(
        "def context_after(bead_id: Undefined, areas):\n    return None\n"
    )

    with pytest.raises(NameError):
        context.load_local_module().context_after.__annotations__  # noqa: B018
