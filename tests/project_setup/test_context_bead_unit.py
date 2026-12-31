"""Solitary unit tests of the bead half of script/context.

Literals in, literals out, no mocks. render_bead turns a bead record into
its heading line, labels and the text fields; bead_by_id and
listed_areas_of choose the bead and which of its labels may select
decisions; unlisted_notices(area_names, area_keys) words one line per area
name (the part after "area:") the areas file does not list (area_keys is
every key of the file, sorted, or None when the file could not be read);
bead_context joins the
bead to the current decisions of its listed areas and those notices, or is
None for an id the export does not hold;
no_bead_message words the refusal for that id on one line. Records are
shaped as bd export writes them: a bead with no labels has no "labels"
key and an empty text field is absent. The wiring (bd, exit codes) is
proved in test_context_blackbox.py.
"""

import pytest

from project_setup import a
from project_setup.scripts import load_script

context = load_script("context")

LISTED = ["api", "web"]
LISTED_AREAS = a.areas().with_area("api").with_area("web").build()
WEB_ONLY = a.areas().with_area("web").build()


def amounts():
    return (
        a.decision()
        .with_id("rb-d1")
        .with_title("Amounts are stored in cents")
        .accepted()
    )


def pages():
    return (
        a.decision()
        .with_id("rb-d3")
        .with_title("Pages render on the server")
        .with_labels("area:web")
        .accepted()
    )


def test_a_bead_with_a_description_is_its_heading_line_its_labels_and_the_description():
    assert context.render_bead(a.bead().build()) == (
        "rb-b1 [OPEN] Export one order\n"
        "Labels: area:api\n"
        "\n"
        "DESCRIPTION\n"
        "  Write one order as JSON.\n"
    )


@pytest.mark.parametrize(
    "record, want",
    [
        pytest.param(
            a.bead()
            .with_design("Use a stream.")
            .with_acceptance_criteria("One file per order.")
            .with_notes("Ask billing.")
            .build(),
            "rb-b1 [OPEN] Export one order\n"
            "Labels: area:api\n"
            "\n"
            "DESCRIPTION\n"
            "  Write one order as JSON.\n"
            "\n"
            "DESIGN\n"
            "  Use a stream.\n"
            "\n"
            "ACCEPTANCE CRITERIA\n"
            "  One file per order.\n"
            "\n"
            "NOTES\n"
            "  Ask billing.\n",
            id="all_four_text_fields_print_in_order_each_under_its_heading",
        ),
        pytest.param(
            a.bead().with_design("").build(),
            "rb-b1 [OPEN] Export one order\n"
            "Labels: area:api\n"
            "\n"
            "DESCRIPTION\n"
            "  Write one order as JSON.\n",
            id="an_empty_design_prints_no_heading",
        ),
        pytest.param(
            a.bead().with_description("").with_notes("Ask billing.").build(),
            "rb-b1 [OPEN] Export one order\n"
            "Labels: area:api\n"
            "\n"
            "NOTES\n"
            "  Ask billing.\n",
            id="an_empty_description_prints_no_heading_and_the_next_field_still_prints",
        ),
        pytest.param(
            a.bead().with_description("Line one.\nLine two.").build(),
            "rb-b1 [OPEN] Export one order\n"
            "Labels: area:api\n"
            "\n"
            "DESCRIPTION\n"
            "  Line one.\n"
            "  Line two.\n",
            id="every_line_of_a_multi_line_field_is_indented_two_spaces",
        ),
    ],
)
def test_render_bead_prints_each_non_empty_text_field_under_its_heading(record, want):
    assert context.render_bead(record) == want


def test_a_bead_with_no_labels_prints_no_labels_line():
    assert context.render_bead(a.bead().with_labels().build()) == (
        "rb-b1 [OPEN] Export one order\n\nDESCRIPTION\n  Write one order as JSON.\n"
    )


def test_a_bead_with_two_labels_prints_them_comma_separated_on_one_line():
    assert context.render_bead(a.bead().with_labels("area:api", "urgent").build()) == (
        "rb-b1 [OPEN] Export one order\n"
        "Labels: area:api, urgent\n"
        "\n"
        "DESCRIPTION\n"
        "  Write one order as JSON.\n"
    )


def test_an_in_progress_bead_prints_its_status_upper_case_with_the_underscore():
    assert context.render_bead(
        a.bead().with_status("in_progress").build()
    ).splitlines()[0] == ("rb-b1 [IN_PROGRESS] Export one order")


def test_bead_by_id_finds_the_record_with_that_id():
    records = [a.bead().with_id("rb-b1").build(), a.bead().with_id("rb-b2").build()]

    assert context.bead_by_id(records, "rb-b2") == a.bead().with_id("rb-b2").build()


def test_bead_by_id_finds_no_record_for_an_id_the_export_does_not_hold():
    assert context.bead_by_id([a.bead().with_id("rb-b1").build()], "rb-zzz") is None


@pytest.mark.parametrize(
    "labels, want",
    [
        pytest.param(
            ["area:web", "area:api"],
            ["api", "web"],
            id="listed_areas_of_the_bead_come_sorted",
        ),
        pytest.param(
            ["area:api)OR(label=area:web"],
            [],
            id="a_label_shaped_like_a_query_names_no_listed_area",
        ),
        pytest.param([], [], id="a_bead_with_no_labels_has_no_areas"),
        pytest.param(
            ["area:billing"], [], id="an_area_the_file_does_not_list_is_left_out"
        ),
        pytest.param(
            ["urgent", "area:api"],
            ["api"],
            id="labels_that_are_not_area_labels_are_ignored",
        ),
    ],
)
def test_listed_areas_of_are_the_area_names_of_the_bead_that_the_areas_file_lists(
    labels, want
):
    assert (
        context.listed_areas_of(a.bead().with_labels(*labels).build(), LISTED) == want
    )


def test_the_context_of_a_bead_with_two_areas_is_the_bead_then_the_decisions_of_both():
    bead = a.bead().with_labels("area:web", "area:api").build()

    assert context.bead_context(
        [bead, amounts().build(), pages().build()], "rb-b1", LISTED_AREAS
    ) == (
        "rb-b1 [OPEN] Export one order\n"
        "Labels: area:web, area:api\n"
        "\n"
        "DESCRIPTION\n"
        "  Write one order as JSON.\n"
        "\n"
        "━━ Dependencies\n"
        "\n"
        "(none)\n"
        "\n"
        "━━ Decisions for: api web\n"
        "\n"
        "rb-d1  Amounts are stored in cents\n"
        "rb-d3  Pages render on the server\n"
        "\n"
        "Read a decision in full, with its rationale: bd show <id>\n"
    )


def test_the_context_of_a_bead_with_a_query_shaped_label_is_the_bead_and_an_empty_decisions_section():
    bead = a.bead().with_labels("area:api)OR(label=area:web").build()

    assert context.bead_context(
        [bead, amounts().build(), pages().build()], "rb-b1", LISTED_AREAS
    ) == (
        "rb-b1 [OPEN] Export one order\n"
        "Labels: area:api)OR(label=area:web\n"
        "\n"
        "DESCRIPTION\n"
        "  Write one order as JSON.\n"
        "\n"
        "━━ Dependencies\n"
        "\n"
        "(none)\n"
        "\n"
        "━━ Decisions for: \n"
        "\n"
        "area:api)OR(label=area:web is not listed; valid areas: api, web\n"
        "Read a decision in full, with its rationale: bd show <id>\n"
    )


def test_the_context_of_a_bead_with_no_labels_is_the_bead_and_an_empty_decisions_section():
    bead = a.bead().with_labels().build()

    assert context.bead_context([bead, amounts().build()], "rb-b1", LISTED_AREAS) == (
        "rb-b1 [OPEN] Export one order\n"
        "\n"
        "DESCRIPTION\n"
        "  Write one order as JSON.\n"
        "\n"
        "━━ Dependencies\n"
        "\n"
        "(none)\n"
        "\n"
        "━━ Decisions for: \n"
        "\n"
        "Read a decision in full, with its rationale: bd show <id>\n"
    )


@pytest.mark.parametrize(
    "areas_map, labels, want_decisions",
    [
        pytest.param(
            WEB_ONLY,
            ["area:api", "area:web"],
            "━━ Decisions for: web\n"
            "\n"
            "area:api is not listed; valid areas: web\n"
            "rb-d3  Pages render on the server\n"
            "\n",
            id="an_area_the_file_does_not_list_selects_no_decision_and_is_not_in_the_heading",
        ),
        pytest.param(
            WEB_ONLY,
            ["area:api"],
            "━━ Decisions for: \n\narea:api is not listed; valid areas: web\n",
            id="a_bead_whose_areas_are_all_unlisted_falls_back_to_no_area_not_to_the_listed_ones",
        ),
        pytest.param(
            a.areas().build(),
            ["area:api", "area:web"],
            "━━ Decisions for: \n"
            "\n"
            "area:api is not listed; valid areas: \n"
            "area:web is not listed; valid areas: \n",
            id="a_file_that_lists_no_area_selects_no_decision",
        ),
        pytest.param(
            a.areas().with_area("Web").with_area("api").with_area("web").build(),
            ["area:Web"],
            "━━ Decisions for: \n\n",
            id="a_badly_formed_key_the_file_holds_is_listed_for_the_notice_yet_selects_no_decision",
        ),
        pytest.param(
            None,
            ["area:api", "area:web"],
            "━━ Decisions for: \n\n",
            id="an_areas_file_that_could_not_be_read_selects_no_decision_and_gives_no_notice",
        ),
    ],
)
def test_only_the_areas_the_file_lists_select_decisions_for_a_bead(
    areas_map, labels, want_decisions
):
    bead = a.bead().with_labels(*labels).build()
    records = [bead, amounts().build(), pages().build()]

    assert context.bead_context(records, "rb-b1", areas_map) == (
        context.render_bead(bead)
        + "\n━━ Dependencies\n\n(none)\n"
        + "\n"
        + want_decisions
        + "Read a decision in full, with its rationale: bd show <id>\n"
    )


@pytest.mark.parametrize(
    "areas_map, labels, want_heading, want_notices",
    [
        pytest.param(
            LISTED_AREAS,
            ["area:billing"],
            "",
            "area:billing is not listed; valid areas: api, web\n",
            id="an_unlisted_area_label_gets_a_notice_naming_the_valid_areas",
        ),
        pytest.param(
            LISTED_AREAS,
            ["area:api", "area:billing"],
            "api",
            "area:billing is not listed; valid areas: api, web\n",
            id="a_listed_label_beside_an_unlisted_one_adds_no_notice_of_its_own",
        ),
        pytest.param(
            LISTED_AREAS,
            ["area:api", "urgent"],
            "api",
            "",
            id="a_label_that_is_not_an_area_gets_no_notice",
        ),
        pytest.param(
            LISTED_AREAS,
            ["area:bill\u2028ing"],
            "",
            "area:bill ing is not listed; valid areas: api, web\n",
            id="a_line_separator_in_a_label_is_named_as_a_space",
        ),
        pytest.param(
            a.areas().with_area("api").with_area("o\u2028ps").with_area("web").build(),
            ["area:billing"],
            "",
            "area:billing is not listed; valid areas: api, o ps, web\n",
            id="a_line_separator_in_a_key_is_named_as_a_space",
        ),
        pytest.param(
            LISTED_AREAS, ["area:api"], "api", "", id="a_listed_label_gets_no_notice"
        ),
        pytest.param(
            LISTED_AREAS, [], "", "", id="a_bead_with_no_labels_gets_no_notice"
        ),
        pytest.param(
            None, ["area:billing"], "", "", id="an_unreadable_areas_file_gets_no_notice"
        ),
    ],
)
def test_the_decisions_section_of_a_bead_opens_with_a_notice_for_each_unlisted_area_label(
    areas_map, labels, want_heading, want_notices
):
    bead = a.bead().with_labels(*labels).build()

    assert context.bead_context([bead], "rb-b1", areas_map) == (
        context.render_bead(bead)
        + "\n━━ Dependencies\n\n(none)\n"
        + f"\n━━ Decisions for: {want_heading}\n\n"
        + want_notices
        + "Read a decision in full, with its rationale: bd show <id>\n"
    )


@pytest.mark.parametrize(
    "names, keys, want",
    [
        pytest.param(
            ["billing"],
            LISTED,
            "area:billing is not listed; valid areas: api, web\n",
            id="one_unlisted_area_name_is_one_line",
        ),
        pytest.param(
            ["zeta", "billing"],
            LISTED,
            "area:zeta is not listed; valid areas: api, web\n"
            "area:billing is not listed; valid areas: api, web\n",
            id="several_unlisted_names_keep_the_order_of_the_names",
        ),
        pytest.param(
            ["Web"], ["Web", "api"], "", id="a_badly_formed_key_still_counts_as_listed"
        ),
        pytest.param(
            ["web "],
            LISTED,
            "area:web  is not listed; valid areas: api, web\n",
            id="a_name_must_equal_a_key_exactly",
        ),
        pytest.param(
            ["bill\ning\u2028x"],
            LISTED,
            "area:bill ing x is not listed; valid areas: api, web\n",
            id="a_line_break_in_a_name_becomes_a_space",
        ),
        pytest.param(
            ["billing"],
            ["api", "o\u2029ps", "we\x1bb"],
            "area:billing is not listed; valid areas: api, o ps, we b\n",
            id="a_control_character_in_a_key_becomes_a_space",
        ),
        pytest.param(
            ["billing"], None, "", id="an_unreadable_areas_file_gives_nothing"
        ),
    ],
)
def test_unlisted_notices_word_one_line_per_area_name_the_file_does_not_list(
    names, keys, want
):
    assert context.unlisted_notices(names, keys) == want


def test_the_context_of_an_id_the_export_does_not_hold_is_none():
    assert (
        context.bead_context(
            [a.bead().build(), amounts().build()], "rb-zzz", LISTED_AREAS
        )
        is None
    )


@pytest.mark.parametrize(
    "bead_id, want",
    [
        pytest.param(
            "rb-zzz",
            "script/context: no bead rb-zzz\n",
            id="a_plain_id_is_named_as_it_is",
        ),
        pytest.param(
            "rb-zzz\nforged",
            "script/context: no bead rb-zzz forged\n",
            id="a_newline_in_the_id_becomes_a_space_so_the_message_stays_one_line",
        ),
        pytest.param(
            "rb-zzz\u2028forged",
            "script/context: no bead rb-zzz forged\n",
            id="a_unicode_line_separator_in_the_id_becomes_a_space",
        ),
        pytest.param(
            "rb-zzz\x1b[31m",
            "script/context: no bead rb-zzz [31m\n",
            id="an_escape_character_in_the_id_becomes_a_space",
        ),
    ],
)
def test_no_bead_message_names_the_id_on_one_line(bead_id, want):
    assert context.no_bead_message(bead_id) == want
