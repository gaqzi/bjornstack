"""Solitary unit tests of the plan sections of script/context <id>.

Between the bead and its decisions, bead_context prints the design of the
bead's epic (the target of its parent-child dependency) and the beads it
depends on by any other type, each with its status and, when closed, the
reason. Literals in, literals out, no mocks. Records are shaped as bd
export writes them: dependencies are items of the bead's "dependencies",
and an epic with no design has no "design" key. The bead render and the
decisions section are pinned in test_context_bead_unit.py, so every case
here has no decision and the same decisions tail.
"""

import pytest

from project_setup import a
from project_setup.scripts import load_script

context = load_script("context")

LISTED = a.areas().with_area("api").with_area("web").build()
NO_DECISIONS = (
    "\n"
    "━━ Decisions for: api\n"
    "\n"
    "Read a decision in full, with its rationale: bd show <id>\n"
)


def export_order():
    return a.bead().with_id("rb-b1").with_title("Export one order")


def epic(id):
    return a.bead().epic().with_id(id).with_labels()


def blocker(id, title):
    return a.bead().with_id(id).with_title(title).with_labels()


def test_a_bead_with_no_epic_and_no_blockers_has_no_epic_section_and_no_dependencies():
    bead = export_order().build()

    assert context.bead_context([bead], "rb-b1", LISTED) == (
        "rb-b1 [OPEN] Export one order\n"
        "Labels: area:api\n"
        "\n"
        "DESCRIPTION\n"
        "  Write one order as JSON.\n"
        "\n"
        "━━ Dependencies\n"
        "\n"
        "(none)\n" + NO_DECISIONS
    )


def test_a_bead_under_an_epic_and_blocked_by_a_bead_prints_that_epics_design_and_the_blocker():
    orders = epic("rb-e1").with_design("Orders are append-only.\nNo order is deleted.")
    refunds = epic("rb-f1").with_design("Refunds are manual.")
    schema = blocker("rb-x1", "Define the order schema")
    bead = export_order().with_parent("rb-e1").blocked_by("rb-x1")
    records = [orders.build(), refunds.build(), schema.build(), bead.build()]

    assert context.bead_context(records, "rb-b1", LISTED) == (
        "rb-b1 [OPEN] Export one order\n"
        "Labels: area:api\n"
        "\n"
        "DESCRIPTION\n"
        "  Write one order as JSON.\n"
        "\n"
        "━━ Epic rb-e1: design\n"
        "\n"
        "  Orders are append-only.\n"
        "  No order is deleted.\n"
        "\n"
        "━━ Dependencies\n"
        "\n"
        "rb-x1 [open] Define the order schema\n" + NO_DECISIONS
    )


def test_an_epic_with_no_design_prints_no_design_under_its_heading():
    bead = export_order().with_parent("rb-g1").build()

    assert context.bead_context([bead, epic("rb-g1").build()], "rb-b1", LISTED) == (
        "rb-b1 [OPEN] Export one order\n"
        "Labels: area:api\n"
        "\n"
        "DESCRIPTION\n"
        "  Write one order as JSON.\n"
        "\n"
        "━━ Epic rb-g1: design\n"
        "\n"
        "  (no design)\n"
        "\n"
        "━━ Dependencies\n"
        "\n"
        "(none)\n" + NO_DECISIONS
    )


def test_an_epic_missing_from_the_records_prints_that_it_was_not_found_in_place_of_the_design():
    bead = export_order().with_parent("rb-g1").build()

    assert context.bead_context([bead], "rb-b1", LISTED) == (
        "rb-b1 [OPEN] Export one order\n"
        "Labels: area:api\n"
        "\n"
        "DESCRIPTION\n"
        "  Write one order as JSON.\n"
        "\n"
        "━━ Epic rb-g1: design\n"
        "\n"
        "(parent rb-g1 not found among dependencies)\n"
        "\n"
        "━━ Dependencies\n"
        "\n"
        "(none)\n" + NO_DECISIONS
    )


@pytest.mark.parametrize(
    "blocking, want_lines",
    [
        pytest.param(
            blocker("rb-x1", "Define the order schema"),
            "rb-x1 [open] Define the order schema\n",
            id="an_open_blocker_prints_its_id_status_and_title",
        ),
        pytest.param(
            blocker("rb-x1", "Define the order schema").with_status("in_progress"),
            "rb-x1 [in_progress] Define the order schema\n",
            id="an_in_progress_blocker_prints_its_status_lower_case_with_the_underscore",
        ),
        pytest.param(
            blocker("rb-y1", "Pick the export format").closed_as("JSON chosen"),
            "rb-y1 [closed] Pick the export format\n  closed: JSON chosen\n",
            id="a_closed_blocker_prints_its_close_reason_on_the_next_line",
        ),
    ],
)
def test_each_blocker_prints_one_line_with_its_status_and_a_closed_one_adds_its_reason(
    blocking, want_lines
):
    blocker_record = blocking.build()
    bead = export_order().blocked_by(blocker_record["id"]).build()

    assert context.bead_context([bead, blocker_record], "rb-b1", LISTED) == (
        "rb-b1 [OPEN] Export one order\n"
        "Labels: area:api\n"
        "\n"
        "DESCRIPTION\n"
        "  Write one order as JSON.\n"
        "\n"
        "━━ Dependencies\n"
        "\n" + want_lines + NO_DECISIONS
    )


@pytest.mark.parametrize(
    "type",
    [
        pytest.param("related", id="a_related_target"),
        pytest.param("discovered-from", id="a_discovered_from_target"),
    ],
)
def test_a_dependency_of_a_type_other_than_blocks_prints_like_a_blocker(type):
    target = blocker("rb-x1", "Define the order schema").build()
    bead = export_order().with_dependency("rb-x1", type).build()

    assert context.bead_context([bead, target], "rb-b1", LISTED) == (
        "rb-b1 [OPEN] Export one order\n"
        "Labels: area:api\n"
        "\n"
        "DESCRIPTION\n"
        "  Write one order as JSON.\n"
        "\n"
        "━━ Dependencies\n"
        "\n"
        "rb-x1 [open] Define the order schema\n" + NO_DECISIONS
    )


def test_a_blocker_missing_from_the_records_prints_that_it_was_not_found_in_place_of_its_line():
    bead = export_order().blocked_by("rb-x1").build()

    assert context.bead_context([bead], "rb-b1", LISTED) == (
        "rb-b1 [OPEN] Export one order\n"
        "Labels: area:api\n"
        "\n"
        "DESCRIPTION\n"
        "  Write one order as JSON.\n"
        "\n"
        "━━ Dependencies\n"
        "\n"
        "rb-x1 (not found among records)\n" + NO_DECISIONS
    )


def test_a_missing_dependency_keeps_its_position_among_the_dependencies_that_are_found():
    first = blocker("rb-x1", "Define the order schema").build()
    last = blocker("rb-z1", "Pick the export format").closed_as("JSON chosen").build()
    bead = (
        export_order()
        .blocked_by("rb-x1")
        .with_dependency("rb-y1", "related")
        .blocked_by("rb-z1")
        .build()
    )

    assert context.bead_context([bead, first, last], "rb-b1", LISTED) == (
        "rb-b1 [OPEN] Export one order\n"
        "Labels: area:api\n"
        "\n"
        "DESCRIPTION\n"
        "  Write one order as JSON.\n"
        "\n"
        "━━ Dependencies\n"
        "\n"
        "rb-x1 [open] Define the order schema\n"
        "rb-y1 (not found among records)\n"
        "rb-z1 [closed] Pick the export format\n"
        "  closed: JSON chosen\n" + NO_DECISIONS
    )
