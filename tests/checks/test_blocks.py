"""Formatting markdown around the managed blocks it holds."""

import pytest

from bs_checks.blocks import BrokenBlock, format_around_blocks
from bs_checks.markdown import format_markdown


def shout(text):
    """A formatter that upper-cases every line but HTML comment lines."""
    return "".join(
        line if line.startswith("<!--") else line.upper()
        for line in text.splitlines(keepends=True)
    )


@pytest.mark.parametrize(
    "text,want",
    [
        pytest.param(
            "one\n<!-- tool:notes -->\nkept\n<!-- /tool:notes -->\ntwo\n",
            "ONE\n<!-- tool:notes -->\nkept\n<!-- /tool:notes -->\nTWO\n",
            id="a block is kept and the text around it is formatted",
        ),
        pytest.param(
            "<!-- My_tool-2:a_B-3 -->\nfirst\n<!-- /My_tool-2:a_B-3 -->\n"
            "one\n"
            "<!-- generated:guards -->\nsecond\n<!-- /generated:guards -->\n",
            "<!-- My_tool-2:a_B-3 -->\nfirst\n<!-- /My_tool-2:a_B-3 -->\n"
            "ONE\n"
            "<!-- generated:guards -->\nsecond\n<!-- /generated:guards -->\n",
            id="each of two blocks is put back where it was",
        ),
        pytest.param(
            "<!-- tool:notes -->\r\nkept\r\n<!-- /tool:notes -->\r\n",
            "<!-- tool:notes -->\r\nkept\r\n<!-- /tool:notes -->\r\n",
            id="a block with CRLF line endings is kept as it is",
        ),
        pytest.param(
            "  <!-- tool:notes -->\none\n",
            "  <!-- TOOL:NOTES -->\nONE\n",
            id="an indented line is not a marker",
        ),
        pytest.param(
            "<!-- tool:notes --> here\none\n",
            "<!-- tool:notes --> here\nONE\n",
            id="a line with text after the comment is not a marker",
        ),
        pytest.param(
            "<!-- tool.x:notes -->\none\n",
            "<!-- tool.x:notes -->\nONE\n",
            id="an owner with a dot does not make a marker",
        ),
    ],
)
def test_format_around_blocks_leaves_managed_blocks_alone(text, want):
    assert format_around_blocks(text, shout) == want


@pytest.mark.slow
@pytest.mark.parametrize(
    "text,want",
    [
        pytest.param(
            "<!-- tool:notes -->\nSee [the spec][Spec].\n<!-- /tool:notes -->\n"
            "\n[spec]: https://example.com/spec\n"
            "[gone]: https://example.com/gone\n",
            "<!-- tool:notes -->\nSee [the spec][Spec].\n<!-- /tool:notes -->\n"
            "\n[spec]: https://example.com/spec\n",
            id="a definition a block uses, ignoring case, is kept and an"
            " unused one is not",
        ),
        pytest.param(
            "See [kept].\n"
            "<!-- tool:notes -->\n[one][] and [two]\n<!-- /tool:notes -->\n"
            "\n[one]: https://example.com/1\n"
            "[two]: https://example.com/2\n"
            "[kept]: https://example.com/kept\n",
            "See [kept].\n\n"
            "<!-- tool:notes -->\n[one][] and [two]\n<!-- /tool:notes -->\n"
            "\n[kept]: https://example.com/kept\n"
            "[one]: https://example.com/1\n"
            "[two]: https://example.com/2\n",
            id="collapsed and shortcut uses keep their definitions, sorted by"
            " label among the others",
        ),
        pytest.param(
            "See [spec].\n"
            "<!-- tool:notes -->\n[spec]\n<!-- /tool:notes -->\n"
            "\n[spec]: https://example.com/spec\n",
            "See [spec].\n\n"
            "<!-- tool:notes -->\n[spec]\n<!-- /tool:notes -->\n"
            "\n[spec]: https://example.com/spec\n",
            id="a definition used in and outside a block is written once",
        ),
        pytest.param(
            "<!-- tool:notes -->\n[spec]\n\n[spec]: https://example.com/spec\n"
            "<!-- /tool:notes -->\n",
            "<!-- tool:notes -->\n[spec]\n\n[spec]: https://example.com/spec\n"
            "<!-- /tool:notes -->\n",
            id="a definition inside a block is not copied out of it",
        ),
        pytest.param(
            "<!-- tool:notes -->\n[spec]\n<!-- /tool:notes -->\n"
            '\n[spec]: https://example.com/spec\n"The title"\n',
            "<!-- tool:notes -->\n[spec]\n<!-- /tool:notes -->\n"
            '\n[spec]: https://example.com/spec "The title"\n',
            id="a definition with its title on the next line keeps the title",
        ),
        pytest.param(
            "<!-- tool:notes -->\n[long]\n<!-- /tool:notes -->\n"
            "\n[long]:\nhttps://example.com/long\n",
            "<!-- tool:notes -->\n[long]\n<!-- /tool:notes -->\n"
            "\n[long]: https://example.com/long\n",
            id="a definition with its destination on the next line is kept",
        ),
        pytest.param(
            "<!-- tool:notes -->\nA claim.[^1]\n<!-- /tool:notes -->\n"
            "\n[^1]: The footnote text that explains the claim.\n",
            "<!-- tool:notes -->\nA claim.[^1]\n<!-- /tool:notes -->\n"
            "\n\\[^1\\]: The footnote text that explains the claim.\n",
            id="a footnote a block refers to is not written twice",
        ),
        pytest.param(
            "<!-- tool:notes -->\n[note]\n<!-- /tool:notes -->\n"
            "\n[note]: a free text the user writes.\n",
            "<!-- tool:notes -->\n[note]\n<!-- /tool:notes -->\n"
            "\n\\[note\\]: a free text the user writes.\n",
            id="a prose line starting with a label a block uses is not"
            " written twice",
        ),
        pytest.param(
            "<!-- tool:notes -->\n[spec]\n<!-- /tool:notes -->\n"
            "\n[spec]: https://example.com/spec\n\n```\ncode\n",
            "<!-- tool:notes -->\n[spec]\n<!-- /tool:notes -->\n"
            "\n```\ncode\n```\n\n[spec]: https://example.com/spec\n",
            id="with a code fence left open at the end, a definition a block"
            " uses is kept and the code is as it was",
        ),
        pytest.param(
            "---\ntitle: Notes\n---\n\n"
            "<!-- tool:notes -->\n[spec]\n<!-- /tool:notes -->\n"
            "\n[spec]: https://example.com/spec\n",
            "---\ntitle: Notes\n---\n\n"
            "<!-- tool:notes -->\n[spec]\n<!-- /tool:notes -->\n"
            "\n[spec]: https://example.com/spec\n",
            id="front matter stays first in a file whose block uses a"
            " definition",
        ),
        pytest.param(
            "---  \ntitle: Notes\n---\n\n"
            "<!-- tool:notes -->\n[spec]\n<!-- /tool:notes -->\n"
            "\n[spec]: https://example.com/spec\n",
            "---\ntitle: Notes\n---\n\n"
            "<!-- tool:notes -->\n[spec]\n<!-- /tool:notes -->\n"
            "\n[spec]: https://example.com/spec\n",
            id="front matter with spaces after its opening line stays first,"
            " without them",
        ),
        pytest.param(
            "---\ntitle: Notes\n---  \n\n"
            "<!-- tool:notes -->\n[spec]\n<!-- /tool:notes -->\n"
            "\n[spec]: https://example.com/spec\n",
            "---\ntitle: Notes\n---\n\n"
            "<!-- tool:notes -->\n[spec]\n<!-- /tool:notes -->\n"
            "\n[spec]: https://example.com/spec\n",
            id="front matter with spaces after its closing line stays first,"
            " without them",
        ),
        pytest.param(
            "---\ntitle: Notes\n----\n\n"
            "<!-- tool:notes -->\n[spec]\n<!-- /tool:notes -->\n"
            "\n[spec]: https://example.com/spec\n",
            "---\ntitle: Notes\n---\n\n"
            "<!-- tool:notes -->\n[spec]\n<!-- /tool:notes -->\n"
            "\n[spec]: https://example.com/spec\n",
            id="front matter closed by four dashes stays first, closed by"
            " three",
        ),
        pytest.param(
            "<!-- tool:notes -->\n```js\nconst a = [\n```\n"
            "and ends with `]`, see [spec].\n<!-- /tool:notes -->\n"
            "\n\nProse after.\n"
            "\n[spec]: https://example.com/spec\n",
            "<!-- tool:notes -->\n```js\nconst a = [\n```\n"
            "and ends with `]`, see [spec].\n<!-- /tool:notes -->\n"
            "\nProse after.\n"
            "\n[spec]: https://example.com/spec\n",
            id="brackets around a code fence line in a block leave the text"
            " after it formatted",
        ),
        pytest.param(
            "<!-- tool:notes -->\n[the\nspec]\n<!-- /tool:notes -->\n"
            "\n[the spec]: https://example.com/spec\n",
            "<!-- tool:notes -->\n[the\nspec]\n<!-- /tool:notes -->\n"
            "\n[the spec]: https://example.com/spec\n",
            id="a label over two lines of a block keeps its definition",
        ),
        pytest.param(
            "<table>\n"
            "<!-- tool:notes -->\n<tr><td>arr[0]</td></tr>\n"
            "<!-- /tool:notes -->\n"
            "    <tr><td>two</td></tr>\n"
            "</table>\n"
            "\nSee [spec].\n"
            "\n[spec]: https://example.com/spec\n",
            "<table>\n"
            "<!-- tool:notes -->\n<tr><td>arr[0]</td></tr>\n"
            "<!-- /tool:notes -->\n"
            "    <tr><td>two</td></tr>\n"
            "</table>\n"
            "\nSee [spec].\n"
            "\n[spec]: https://example.com/spec\n",
            id="bracketed text in a block inside an HTML table leaves the"
            " indented row after it as it was",
        ),
    ],
)
def test_format_around_blocks_keeps_definitions_a_block_uses(text, want):
    once = format_around_blocks(text, format_markdown)

    assert (once, format_around_blocks(once, format_markdown)) == (
        want,
        want,
    )


@pytest.mark.parametrize(
    "text,marker",
    [
        pytest.param(
            "<!-- tool:notes -->\none\n",
            "<!-- tool:notes -->",
            id="an opening with no closing names the opening",
        ),
        pytest.param(
            "one\n<!-- /tool:notes -->\n",
            "<!-- /tool:notes -->",
            id="a closing with no opening names the closing",
        ),
        pytest.param(
            "<!-- tool:notes -->\n<!-- tool:other -->\n<!-- /tool:notes -->\n",
            "<!-- tool:other -->",
            id="an opening inside a block names that opening",
        ),
        pytest.param(
            "<!-- tool:notes -->\n<!-- /tool:other -->\n<!-- /tool:notes -->\n",
            "<!-- /tool:other -->",
            id="another block's closing inside a block names that closing",
        ),
        pytest.param(
            "<!-- tool:notes -->\r\none\r\n",
            "<!-- tool:notes -->",
            id="a CRLF line ending is not part of the named marker",
        ),
    ],
)
def test_format_around_blocks_refuses_a_broken_marker(text, marker):
    with pytest.raises(BrokenBlock) as refused:
        format_around_blocks(text, shout)

    assert refused.value.marker == marker
