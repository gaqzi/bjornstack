"""Managed blocks: text another tool writes and keeps in a markdown file.

A block runs from a line `<!-- owner:name -->` to the line
`<!-- /owner:name -->`. Blocks are not nested.
"""

import re

_MARKER = re.compile(r"<!-- (/?)([A-Za-z0-9_-]+:[A-Za-z0-9_-]+) -->")
# Bracketed text with no brackets and no blank line inside.
_LABEL = re.compile(r"\[(?:[^\[\]\n]|\n(?![ \t\r]*\n))+\]")
# Link reference definitions as mdformat writes them, one after the other.
_DEFINITIONS = re.compile(
    r'(?:\[(?:[^\[\]\\]|\\.)+\]: \S+(?: "(?:[^"\\]|\\.)*")?\n)+'
)
# What stands in for block number {}.
_STAND_IN = "<!-- bs-fmt block {} -->\n"


class BrokenBlock(Exception):
    """A marker line without its partner, or another marker inside a block.

    marker is the offending line, without its line ending.
    """

    def __init__(self, marker):
        super().__init__(marker)
        self.marker = marker


def format_around_blocks(text, format_text):
    """Return text formatted by format_text, its managed blocks unchanged.

    format_text takes and returns a str. It sees a stand-in in place of each
    block: an HTML comment line, which it must keep. When a block has
    bracketed text and the text outside may hold a link reference definition,
    format_text is called a second time, with each such label as a paragraph
    before the same text, and only the definitions that end its result are
    used. A block that ends the text with no newline gets one. Raises
    BrokenBlock, and whatever format_text raises.
    """
    masked, blocks = _mask_blocks(text)
    formatted = format_text(masked)
    # The labels are only in a second run: their blank lines would change how
    # the text around a block is read.
    labels = _label_paragraphs(blocks)
    if "]:" in masked and labels:
        formatted = _take_definitions(formatted, format_text(labels + masked))
    for number, block in enumerate(blocks):
        formatted = formatted.replace(_STAND_IN.format(number), block, 1)
    return formatted


def _label_paragraphs(blocks):
    """Return every label of blocks once, each a paragraph on one line."""
    labels = dict.fromkeys(
        " ".join(label.split())
        for block in blocks
        for label in _LABEL.findall(block)
    )
    return "".join(f"{label}\n\n" for label in labels)


def _take_definitions(formatted, seen):
    """Return formatted ending in the definitions that end seen, if any."""
    _, definitions = _split_definitions(seen)
    if not definitions:
        return formatted
    body, own = _split_definitions(formatted)
    if not own:
        body += "\n"
    return body + definitions


def _split_definitions(text):
    """Return text up to its closing definitions, and those definitions."""
    body, blank, last = text.rpartition("\n\n")
    if _DEFINITIONS.fullmatch(last):
        return body + blank, last
    return text, ""


def _mask_blocks(text):
    """Return text with a stand-in line for each block, and the blocks."""
    outside = []
    blocks = []
    block = []
    opening = None
    for line in re.split(r"(?<=\n)", text):
        bare = line.rstrip("\r\n")
        marker = _MARKER.fullmatch(bare)
        if opening is None:
            if marker is None:
                outside.append(line)
                continue
            if marker[1]:
                raise BrokenBlock(bare)
            opening = marker
            block = [line]
            continue
        block.append(line)
        if marker is None:
            continue
        if not marker[1] or marker[2] != opening[2]:
            raise BrokenBlock(bare)
        outside.append(_STAND_IN.format(len(blocks)))
        whole = "".join(block)
        blocks.append(whole if whole.endswith("\n") else whole + "\n")
        opening = None
    if opening is not None:
        raise BrokenBlock(opening[0])
    return "".join(outside), blocks
