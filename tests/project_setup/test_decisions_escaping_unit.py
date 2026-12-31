"""Solitary unit tests of how script/decisions keeps bead text from forging the index.

Two kinds of test. The acceptance rows run render_index and read the result
back the way a reader's renderer does (markdown-it with the table and
footnote plugins): the headings, the rendered text of one entry, the cells of
one row. The direct tests pin the escaping functions flat (one-line text),
cell (table cells) and prose (free text) on literals, including what the
rows miss: leading spaces before a marker, longer fences, a lone "-", the
C1 controls, U+2029, a backslash in a cell, trimmed newlines.
"""

from itertools import pairwise

import pytest
from markdown_it import MarkdownIt
from mdit_py_plugins.footnote import footnote_plugin

from project_setup import a
from project_setup.scripts import load_script

decisions = load_script("decisions")


def parsed(markdown):
    return MarkdownIt("commonmark").enable("table").use(footnote_plugin).parse(markdown)


def inline_text(inline):
    """What a reader sees of one inline token: text and code, no raw HTML."""
    shown = {"text": None, "code_inline": None}
    return "".join(
        "\n"
        if child.type in ("softbreak", "hardbreak")
        else child.content
        if child.type in shown
        else ""
        for child in inline.children
    )


def headings_of(markdown):
    """The texts of the headings of levels 1 to 3, in order."""
    tokens = parsed(markdown)
    return [
        inline_text(after)
        for token, after in pairwise(tokens)
        if token.type == "heading_open" and token.tag in ("h1", "h2", "h3")
    ]


def entry_text_of(markdown, heading):
    """The rendered text under the heading with this text, up to the next heading of level 3 or above."""
    tokens = parsed(markdown)
    current = None
    collected = []
    for before, token in zip([None] + tokens, tokens):
        if token.type != "inline":
            continue
        if (
            before is not None
            and before.type == "heading_open"
            and before.tag in ("h1", "h2", "h3")
        ):
            current = inline_text(token)
        elif current == heading:
            collected.append(inline_text(token))
    return "\n".join(collected)


def cells_of_row(markdown, bead):
    """The rendered cells of the table row whose first cell is this bead."""
    tokens = parsed(markdown)
    rows = []
    for token, after in pairwise(tokens):
        if token.type == "tr_open":
            rows.append([])
        elif token.type in ("th_open", "td_open"):
            rows[-1].append(inline_text(after))
    return next(row for row in rows if row[:1] == [bead])


def control_characters_in(text):
    """The code points of every control or line separator in text, newline aside."""
    return [
        f"U+{ord(c):04X}"
        for c in text
        if c != "\n"
        and (ord(c) < 0x20 or 0x7F <= ord(c) <= 0x9F or c in "\u2028\u2029")
    ]


def d1():
    return (
        a.decision()
        .with_title("Amounts are stored in cents")
        .accepted()
        .with_created_at("2026-11-01T09:00:00Z")
    )


def d2():
    return (
        a.decision()
        .with_id("rb-d2")
        .with_title("Amounts are stored as text")
        .accepted()
        .with_created_at("2026-11-01T10:00:00Z")
    )


def d3():
    return (
        a.decision()
        .with_id("rb-d3")
        .with_title("Orders expire after 30 days")
        .with_created_at("2026-11-01T11:00:00Z")
    )


def index_of(second):
    return decisions.render_index([d1().build(), second.build(), d3().build()])


def expected_headings(second="rb-d2: Amounts are stored as text"):
    return [
        "Decisions",
        "Accepted",
        "rb-d1: Amounts are stored in cents",
        second,
        "To decide",
        "rb-d3: Orders expire after 30 days",
        "Superseded or withdrawn",
    ]


def test_an_index_of_plain_text_has_one_heading_per_entry_and_section():
    got = headings_of(index_of(d2()))

    assert got == expected_headings()


@pytest.mark.parametrize(
    "field, text, second_heading",
    [
        pytest.param(
            "title",
            "Amounts\n## To decide",
            "rb-d2: Amounts ## To decide",
            id="a_newline_in_a_title_does_not_start_a_heading",
        ),
        pytest.param(
            "description",
            "## To decide",
            "rb-d2: Amounts are stored as text",
            id="a_heading_in_a_description_is_not_a_heading",
        ),
        pytest.param(
            "description",
            "Totals\n===",
            "rb-d2: Amounts are stored as text",
            id="a_setext_equals_underline_does_not_make_a_heading",
        ),
        pytest.param(
            "description",
            "Totals\n---",
            "rb-d2: Amounts are stored as text",
            id="a_setext_dash_underline_does_not_make_a_heading",
        ),
        pytest.param(
            "description",
            "```",
            "rb-d2: Amounts are stored as text",
            id="a_backtick_fence_does_not_swallow_the_rest",
        ),
        pytest.param(
            "description",
            "~~~",
            "rb-d2: Amounts are stored as text",
            id="a_tilde_fence_does_not_swallow_the_rest",
        ),
        pytest.param(
            "notes",
            "<!--",
            "rb-d2: Amounts are stored as text",
            id="an_html_comment_in_notes_does_not_swallow_the_rest",
        ),
        pytest.param(
            "description",
            "> ## To decide",
            "rb-d2: Amounts are stored as text",
            id="a_quoted_heading_is_not_a_heading",
        ),
        pytest.param(
            "description",
            "- ## To decide",
            "rb-d2: Amounts are stored as text",
            id="a_dash_item_heading_is_not_a_heading",
        ),
        pytest.param(
            "description",
            "* ## To decide",
            "rb-d2: Amounts are stored as text",
            id="a_star_item_heading_is_not_a_heading",
        ),
        pytest.param(
            "description",
            "+ ## To decide",
            "rb-d2: Amounts are stored as text",
            id="a_plus_item_heading_is_not_a_heading",
        ),
        pytest.param(
            "description",
            "1. ## To decide",
            "rb-d2: Amounts are stored as text",
            id="a_numbered_item_heading_is_not_a_heading",
        ),
        pytest.param(
            "description",
            "1) ## To decide",
            "rb-d2: Amounts are stored as text",
            id="a_parenthesis_numbered_item_heading_is_not_a_heading",
        ),
        pytest.param(
            "notes",
            "[^1]: note\n    ## To decide",
            "rb-d2: Amounts are stored as text",
            id="a_footnote_definition_does_not_hide_a_heading",
        ),
        pytest.param(
            "title",
            "Pay <plaintext> later",
            "rb-d2: Pay <plaintext> later",
            id="a_plaintext_tag_in_a_title_does_not_swallow_the_rest",
        ),
        pytest.param(
            "title",
            "Pay <textarea> later",
            "rb-d2: Pay <textarea> later",
            id="a_textarea_tag_in_a_title_does_not_swallow_the_rest",
        ),
    ],
)
def test_bead_text_opens_no_block_that_outlives_its_entry(field, text, second_heading):
    got = headings_of(index_of(getattr(d2(), f"with_{field}")(text)))

    assert got == expected_headings(second_heading)


@pytest.mark.parametrize(
    "reason",
    [
        pytest.param("<style> was chosen", id="a_style_tag_in_a_close_reason"),
        pytest.param("<script> won", id="a_script_tag_in_a_close_reason"),
    ],
)
def test_an_html_tag_in_a_close_reason_shows_as_written(reason):
    got = entry_text_of(
        index_of(d2().closed_as(reason)), "rb-d2: Amounts are stored as text"
    )

    assert f"Closed: {reason}" in got


@pytest.mark.parametrize(
    "reason",
    [
        pytest.param("<style> was chosen", id="a_style_tag_in_a_close_reason"),
        pytest.param("<script> won", id="a_script_tag_in_a_close_reason"),
    ],
)
def test_an_html_tag_in_a_close_reason_leaves_the_last_headings_in_place(reason):
    got = headings_of(index_of(d2().closed_as(reason)))[-2:]

    assert got == ["Superseded or withdrawn", "rb-d2: Amounts are stored as text"]


def test_a_pipe_in_a_title_stays_in_its_cell():
    got = cells_of_row(index_of(d2().with_title("Pay | ship")), "rb-d2")

    assert got == ["rb-d2", "Pay | ship", "api"]


def test_control_characters_in_a_title_become_spaces_in_its_cell():
    got = cells_of_row(
        index_of(d2().with_title("Amounts\x1bin\u2028whole\u0085cents")), "rb-d2"
    )

    assert got == ["rb-d2", "Amounts in whole cents", "api"]


def test_the_index_holds_no_control_character_when_a_title_does():
    got = control_characters_in(
        index_of(d2().with_title("Amounts\x1bin\u2028whole\u0085cents"))
    )

    assert got == []


@pytest.mark.parametrize(
    "text",
    [
        pytest.param("<b>bold</b>", id="an_html_tag_in_a_description"),
        pytest.param(
            "[ref]: http://example.com",
            id="a_link_reference_definition_in_a_description",
        ),
        pytest.param("## Forged", id="a_heading_marker_in_a_description"),
    ],
)
def test_markup_in_a_description_shows_as_written(text):
    got = entry_text_of(
        index_of(d2().with_description(text)), "rb-d2: Amounts are stored as text"
    )

    assert text in got


def test_an_area_label_with_a_newline_and_a_pipe_forges_neither_a_heading_nor_a_cell():
    index = index_of(d2().with_labels("area:api", "area:x\n## y|z"))

    got = {"headings": headings_of(index), "d2_cells": cells_of_row(index, "rb-d2")}

    assert got == {
        "headings": expected_headings(),
        "d2_cells": ["rb-d2", "Amounts are stored as text", "api, x ## y|z"],
    }


@pytest.mark.parametrize(
    "text, want",
    [
        pytest.param(
            "Amounts\x1bin\u2028whole\u0085cents",
            "Amounts in whole cents",
            id="c0_line_separator_and_next_line_become_spaces",
        ),
        pytest.param("a\nb", "a b", id="a_newline_becomes_a_space"),
        pytest.param("a\tb", "a b", id="a_tab_becomes_a_space"),
        pytest.param("a\x00b", "a b", id="nul_becomes_a_space"),
        pytest.param("a\x7fb", "a b", id="del_becomes_a_space"),
        pytest.param("a\x9bb", "a b", id="a_c1_control_becomes_a_space"),
        pytest.param("a\u2029b", "a b", id="the_paragraph_separator_becomes_a_space"),
        pytest.param("a\xa0b", "a\xa0b", id="a_no_break_space_just_past_c1_stays"),
        pytest.param(
            "Pay <plaintext> later",
            "Pay &lt;plaintext> later",
            id="a_less_than_becomes_an_entity",
        ),
        pytest.param(
            "<!-- x", "&lt;!-- x", id="a_comment_opener_inside_a_title_is_defused"
        ),
        pytest.param("a | b", "a | b", id="a_pipe_stays"),
        pytest.param("a\\b", "a\\b", id="a_backslash_stays"),
        pytest.param("rb-d1", "rb-d1", id="an_id_stays"),
        pytest.param("", "", id="empty_stays_empty"),
    ],
)
def test_flat(text, want):
    got = decisions.flat(text)

    assert got == want


@pytest.mark.parametrize(
    "text, want",
    [
        pytest.param("Pay | ship", "Pay \\| ship", id="a_pipe_is_escaped"),
        pytest.param("a\\b", "a\\\\b", id="a_backslash_is_doubled"),
        pytest.param(
            "a\\|b",
            "a\\\\\\|b",
            id="a_backslash_before_a_pipe_is_doubled_and_the_pipe_escaped",
        ),
        pytest.param(
            "a<b|c", "a&lt;b\\|c", id="a_less_than_becomes_an_entity_beside_a_pipe"
        ),
        pytest.param("a\x1bb\u2028c", "a b c", id="controls_become_spaces"),
        pytest.param("api, web", "api, web", id="plain_text_stays"),
    ],
)
def test_cell(text, want):
    got = decisions.cell(text)

    assert got == want


@pytest.mark.parametrize(
    "text, want",
    [
        pytest.param(
            "## To decide", "\\## To decide", id="a_heading_marker_is_escaped"
        ),
        pytest.param(
            "   ## To decide",
            "\\## To decide",
            id="a_heading_marker_after_three_spaces_is_escaped",
        ),
        pytest.param("#", "\\#", id="an_empty_heading_is_escaped"),
        pytest.param("###### six", "\\###### six", id="a_level_six_heading_is_escaped"),
        pytest.param(
            "####### seven",
            "####### seven",
            id="seven_hashes_are_not_a_heading_and_stay",
        ),
        pytest.param("#tag", "#tag", id="a_hash_without_a_space_stays"),
        pytest.param(
            "    ## indented",
            "    ## indented",
            id="a_heading_marker_after_four_spaces_stays",
        ),
        pytest.param(
            "Totals\n===", "Totals\n\\===", id="an_equals_underline_is_escaped"
        ),
        pytest.param("Totals\n---", "Totals\n\\---", id="a_dash_underline_is_escaped"),
        pytest.param("-", "\\-", id="a_lone_dash_is_escaped"),
        pytest.param(
            "   ---", "\\---", id="an_underline_after_three_spaces_is_escaped"
        ),
        pytest.param("=== x", "=== x", id="equals_followed_by_text_stays"),
        pytest.param("```", "\\```", id="a_backtick_fence_is_escaped"),
        pytest.param(
            "```python",
            "\\```python",
            id="a_backtick_fence_with_an_info_string_is_escaped",
        ),
        pytest.param("~~~", "\\~~~", id="a_tilde_fence_is_escaped"),
        pytest.param("~~~~", "\\~~~~", id="a_longer_tilde_fence_is_escaped"),
        pytest.param("  ```", "\\```", id="a_fence_after_two_spaces_is_escaped"),
        pytest.param("``", "``", id="two_backticks_stay"),
        pytest.param("> quote", "\\> quote", id="a_quote_marker_is_escaped"),
        pytest.param(">", "\\>", id="a_lone_quote_marker_is_escaped"),
        pytest.param(
            "[^1]: note", "\\[^1]: note", id="a_footnote_definition_is_escaped"
        ),
        pytest.param(
            "[ref]: http://example.com",
            "\\[ref]: http://example.com",
            id="a_link_reference_definition_is_escaped",
        ),
        pytest.param("- x", "\\- x", id="a_dash_bullet_is_escaped"),
        pytest.param("* x", "\\* x", id="a_star_bullet_is_escaped"),
        pytest.param("+ x", "\\+ x", id="a_plus_bullet_is_escaped"),
        pytest.param("*", "\\*", id="a_lone_star_is_escaped"),
        pytest.param("+", "\\+", id="a_lone_plus_is_escaped"),
        pytest.param("   - x", "\\- x", id="a_bullet_after_three_spaces_is_escaped"),
        pytest.param("-x", "-x", id="a_dash_without_a_space_stays"),
        pytest.param("*bold*", "*bold*", id="emphasis_stays"),
        pytest.param("    - x", "    - x", id="a_bullet_after_four_spaces_stays"),
        pytest.param("1. x", "1\\. x", id="a_period_numbered_item_is_escaped"),
        pytest.param("1) x", "1\\) x", id="a_parenthesis_numbered_item_is_escaped"),
        pytest.param("12. x", "12\\. x", id="a_two_digit_number_is_escaped"),
        pytest.param(
            "   3) x", "3\\) x", id="a_numbered_item_after_three_spaces_is_escaped"
        ),
        pytest.param(
            "<b>bold</b>", "&lt;b>bold&lt;/b>", id="every_tag_opener_becomes_an_entity"
        ),
        pytest.param("<!--", "&lt;!--", id="a_comment_opener_is_defused"),
        pytest.param(
            "a < b", "a &lt; b", id="a_less_than_inside_a_line_becomes_an_entity"
        ),
        pytest.param(
            "ok\n- x\n> y", "ok\n\\- x\n\\> y", id="every_line_is_escaped_on_its_own"
        ),
        pytest.param("a\nb", "a\nb", id="a_newline_stays"),
        pytest.param("a\r\nb", "a\nb", id="a_carriage_return_is_removed"),
        pytest.param("a\tb", "ab", id="a_tab_is_removed"),
        pytest.param("a\x00b", "ab", id="nul_is_removed"),
        pytest.param("a\x0bb", "ab", id="a_vertical_tab_is_removed"),
        pytest.param("a\x1bb", "ab", id="escape_is_removed"),
        pytest.param("a\x7fb", "ab", id="del_is_removed"),
        pytest.param("a\x9bb", "ab", id="a_c1_control_is_removed"),
        pytest.param("a\u0085b", "ab", id="next_line_is_removed"),
        pytest.param("a\u2028b", "ab", id="the_line_separator_is_removed"),
        pytest.param("a\u2029b", "ab", id="the_paragraph_separator_is_removed"),
        pytest.param(
            "\x1b## x",
            "\\## x",
            id="a_control_before_a_marker_is_removed_before_the_marker_is_seen",
        ),
        pytest.param(
            "\u2028- x",
            "\\- x",
            id="a_separator_before_a_bullet_is_removed_before_the_bullet_is_seen",
        ),
        pytest.param("\n\nabc\n\n", "abc", id="newlines_around_the_text_are_trimmed"),
        pytest.param("\n\n", "", id="only_newlines_trim_to_nothing"),
        pytest.param("abc\n\n\nd", "abc\n\n\nd", id="newlines_inside_the_text_stay"),
        pytest.param(
            "\n\n## x\n", "\\## x", id="trimming_leaves_the_escaped_first_line"
        ),
        pytest.param("", "", id="empty_stays_empty"),
    ],
)
def test_prose(text, want):
    got = decisions.prose(text)

    assert got == want


def test_a_row_escapes_the_id_and_the_title_for_a_cell():
    got = decisions.render_row(
        a.decision().with_id("rb-d2|x").with_title("a\\b|c<d").build()
    )

    assert got == "| rb-d2\\|x | a\\\\b\\|c&lt;d | api |\n"


def test_an_entry_flattens_the_id_the_title_the_close_reason_and_the_replacing_id():
    got = decisions.render_entry(
        a.decision()
        .with_id("rb-d2\n## x")
        .with_title("T\u2028<i>")
        .closed_as("a\x1b<b>")
        .superseded_by("rb-d1\n# y")
        .build()
    )

    assert got == (
        "### rb-d2 ## x: T &lt;i>\n\nAreas: api"
        "  \nClosed: a &lt;b>  \nSuperseded by: rb-d1 # y\n\nd\n"
    )


def test_an_entry_escapes_the_description_and_the_notes_as_prose():
    got = decisions.render_entry(
        d1().with_description("\n## A\n").with_notes("> B\n\n").build()
    )

    assert got == (
        "### rb-d1: Amounts are stored in cents\n\nAreas: api\n\n"
        "\\## A\n\n#### How it was decided\n\n\\> B\n"
    )
