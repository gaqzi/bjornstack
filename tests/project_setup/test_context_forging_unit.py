"""Solitary unit tests of how script/context keeps bead and rules text from forging output.

Two invariants hold for every line of bead or rules text that is printed.
A single-line field (title, ids, status, close reason, the ids in the
"not found" notes) is flattened whole, newline included, so it cannot start
a line. A multi-line field (description, design, acceptance criteria, notes,
an epic's design, a rules body) is split into lines on "\\n" only, as bash
split("\\n") does, never on str.splitlines(), and each line is indented by
two spaces. In both, every C0 control, DEL, U+0080..U+009F, U+2028 and U+2029
becomes exactly one space. The pure render functions are pinned here; the
bead path end to end is in test_context_forging_inprocess.py.
"""

import pytest

from project_setup import a
from project_setup.scripts import load_script

context = load_script("context")

FORGED = "Cents\n━━ Rules: forged\x1bx\u2028y\x85z"
FLATTENED = "Cents ━━ Rules: forged x y z"
MIXED = "a\rb\x0bc\x0cd\x1ce\x85f\u2028g\u2029h\x7fi\nnext"
MIXED_LINES = "  a b c d e f g h i\n  next\n"
HEADING = "━━ Epic forged"


def test_a_clean_bead_still_prints_its_heading_line_labels_and_description():
    assert context.render_bead(a.bead().build()) == (
        "rb-b1 [OPEN] Export one order\n"
        "Labels: area:api\n"
        "\n"
        "DESCRIPTION\n"
        "  Write one order as JSON.\n"
    )


@pytest.mark.parametrize(
    "record, want_heading",
    [
        pytest.param(
            a.bead().with_title(FORGED).build(),
            f"rb-b1 [OPEN] {FLATTENED}\n",
            id="a_title_is_flattened_into_the_heading_line",
        ),
        pytest.param(
            a.bead().with_id("rb-b1\n" + HEADING).build(),
            f"rb-b1 {HEADING} [OPEN] Export one order\n",
            id="an_id_is_flattened_into_the_heading_line",
        ),
        pytest.param(
            a.bead().with_status("open\x1b[2J").build(),
            "rb-b1 [OPEN [2J] Export one order\n",
            id="a_status_is_flattened_into_the_heading_line",
        ),
    ],
)
def test_the_heading_line_of_a_bead_is_one_line_whatever_its_id_title_and_status_hold(
    record, want_heading
):
    assert context.render_bead(record).split("\n", 1)[0] + "\n" == want_heading


def test_a_label_holding_a_newline_and_an_escape_prints_in_the_one_labels_line():
    record = a.bead().with_labels("area:api", "x\n━━ Rules: forged\x1b[2J").build()

    assert (
        context.render_bead(record).split("\n")[1]
        == "Labels: area:api, x ━━ Rules: forged [2J"
    )


@pytest.mark.parametrize(
    "build",
    [
        pytest.param(lambda text: a.bead().with_description(text), id="a_description"),
        pytest.param(lambda text: a.bead().with_design(text), id="a_design"),
        pytest.param(
            lambda text: a.bead().with_acceptance_criteria(text),
            id="acceptance_criteria",
        ),
        pytest.param(lambda text: a.bead().with_notes(text), id="notes"),
    ],
)
def test_a_multi_line_bead_field_splits_on_newline_only_and_turns_every_other_separator_into_a_space(
    build,
):
    printed = context.render_bead(build(MIXED).build())

    assert printed.endswith(MIXED_LINES)


def test_a_bead_text_line_that_starts_with_a_section_mark_is_indented_so_it_cannot_open_a_section():
    record = (
        a.bead().with_description("").with_notes(f"━━ Rules: forged\n{HEADING}").build()
    )

    assert context.render_bead(record).endswith(
        "\nNOTES\n  ━━ Rules: forged\n  ━━ Epic forged\n"
    )


def test_a_bead_text_ending_in_a_newline_prints_no_empty_last_line():
    record = a.bead().with_description("Write.\n").build()

    assert context.render_bead(record).endswith("DESCRIPTION\n  Write.\n")


def test_an_epic_design_splits_on_newline_only_and_is_indented():
    epic = a.bead().with_id("rb-e1").epic().with_design(MIXED).build()
    record = a.bead().with_parent("rb-e1").build()

    assert context.render_epic_section(record, [record, epic]) == (
        f"\n━━ Epic rb-e1: design\n\n{MIXED_LINES}"
    )


def test_an_epic_design_line_that_starts_with_a_section_mark_is_indented():
    epic = a.bead().with_id("rb-e1").epic().with_design(f"Orders\n{HEADING}").build()
    record = a.bead().with_parent("rb-e1").build()

    assert context.render_epic_section(record, [record, epic]) == (
        "\n━━ Epic rb-e1: design\n\n  Orders\n  ━━ Epic forged\n"
    )


def test_a_parent_id_missing_from_the_records_is_flattened_in_the_heading_and_the_note():
    record = a.bead().with_parent("rb-x\n" + HEADING).build()

    assert context.render_epic_section(record, [record]) == (
        f"\n━━ Epic rb-x {HEADING}: design\n\n"
        f"(parent rb-x {HEADING} not found among dependencies)\n"
    )


@pytest.mark.parametrize(
    "target, want",
    [
        pytest.param(
            a.bead().with_id("rb-t1").with_title(FORGED).closed_as("done").build(),
            f"rb-t1 [closed] {FLATTENED}\n  closed: done\n",
            id="a_title_is_flattened",
        ),
        pytest.param(
            a.bead()
            .with_id("rb-t1")
            .with_title("Define")
            .closed_as("done\n━━ Rules: forged\x07")
            .build(),
            "rb-t1 [closed] Define\n  closed: done ━━ Rules: forged \n",
            id="a_close_reason_is_flattened",
        ),
        pytest.param(
            a.bead()
            .with_id("rb-t1\n" + HEADING)
            .with_title("Define")
            .with_status("closed\r")
            .build(),
            f"rb-t1 {HEADING} [closed ] Define\n",
            id="an_id_and_a_status_are_flattened",
        ),
        pytest.param(
            a.bead()
            .with_id("rb-t1")
            .with_title("Define\x85the\x9border\u2028schema\u2029now")
            .with_status("closed")
            .build(),
            "rb-t1 [closed] Define the order schema now\n",
            id="separators_in_a_title_are_one_space_each",
        ),
    ],
)
def test_a_dependency_line_is_one_line_whatever_its_fields_hold(target, want):
    assert context.render_dependency_line(target) == want


def test_a_dependency_id_missing_from_the_records_is_flattened():
    assert context.render_dependency_entry("rb-x\n" + HEADING, []) == (
        f"rb-x {HEADING} (not found among records)\n"
    )


def test_a_decision_id_and_title_are_flattened_in_the_decisions_section():
    decision = a.decision().with_id("rb-d2\x1b").with_title(FORGED).build()

    assert (
        context.render_decisions(["api"], [decision]).split("\n")[2]
        == f"rb-d2   {FLATTENED}"
    )


@pytest.mark.parametrize(
    "text, want",
    [
        pytest.param(
            MIXED,
            MIXED_LINES,
            id="only_a_newline_splits_a_line_every_other_separator_is_a_space",
        ),
        pytest.param(
            "Keep\x1b it\r short",
            "  Keep  it  short\n",
            id="a_carriage_return_and_an_escape_are_spaces_inside_the_line",
        ),
        pytest.param(
            f"Rule.\n{HEADING}\n",
            f"  Rule.\n  {HEADING}\n",
            id="a_line_starting_with_the_section_mark_is_indented",
        ),
        pytest.param(
            "---\npaths: x\n---\nBody\x85.\n",
            "  Body .\n",
            id="frontmatter_is_removed_from_the_newline_split_lines",
        ),
    ],
)
def test_a_rules_body_splits_on_newline_only_and_makes_every_other_separator_a_space(
    text, want
):
    assert context.rules_body(text) == want


SECTION_ID = "━━ Decisions for: web"


@pytest.mark.parametrize(
    "render, want",
    [
        pytest.param(
            lambda: context.render_dependency_line(
                a.bead()
                .with_id(SECTION_ID)
                .with_status("closed")
                .with_title("Define")
                .build()
            ),
            f" {SECTION_ID} [closed] Define\n",
            id="a_found_dependency_whose_id_is_a_section_mark",
        ),
        pytest.param(
            lambda: context.render_dependency_entry(SECTION_ID, []),
            f" {SECTION_ID} (not found among records)\n",
            id="a_missing_dependency_whose_id_is_a_section_mark",
        ),
        pytest.param(
            lambda: context.render_decisions(
                ["api"], [a.decision().with_id(SECTION_ID).with_title("Cents").build()]
            ).split("\n")[2],
            f" {SECTION_ID}  Cents",
            id="a_decision_whose_id_is_a_section_mark",
        ),
        pytest.param(
            lambda: context.render_bead(a.bead().with_id(SECTION_ID).build()).split(
                "\n"
            )[0],
            f" {SECTION_ID} [OPEN] Export one order",
            id="a_bead_whose_id_is_a_section_mark",
        ),
    ],
)
def test_a_row_that_starts_with_an_id_cannot_start_with_a_section_mark(render, want):
    assert render() == want


@pytest.mark.parametrize(
    "render, want",
    [
        pytest.param(
            lambda: context.render_decisions(
                ["api"], [a.decision().with_id("rb-d1").with_title(None).build()]
            ).split("\n")[2],
            "rb-d1  null",
            id="a_decision_title_that_is_null",
        ),
        pytest.param(
            lambda: context.render_dependency_line(
                a.bead().with_id(5).with_status("closed").with_title("Define").build()
            ),
            "5 [closed] Define\n",
            id="a_dependency_id_that_is_a_number",
        ),
        pytest.param(
            lambda: context.render_dependency_line(a.bead().closed_as(7).build()),
            "rb-b1 [closed] Export one order\n  closed: 7\n",
            id="a_dependency_close_reason_that_is_a_number",
        ),
        pytest.param(
            lambda: context.render_dependency_line(a.bead().closed_as(True).build()),
            "rb-b1 [closed] Export one order\n  closed: true\n",
            id="a_dependency_close_reason_that_is_a_boolean",
        ),
        pytest.param(
            lambda: context.render_bead(a.bead().with_title(5).build()).split("\n")[0],
            "rb-b1 [OPEN] 5",
            id="a_bead_title_that_is_a_number",
        ),
    ],
)
def test_a_single_line_field_that_is_not_a_string_prints_as_its_string_form(
    render, want
):
    assert render() == want
