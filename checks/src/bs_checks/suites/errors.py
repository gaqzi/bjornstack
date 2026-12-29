"""The error of a failed test, from what its report says."""

import re
import textwrap

# An escape as it is, as pytest writes it and as gotestsum does.
_COLOUR = re.compile("(?:\x1b|#x1B|\ufffd)\\[[0-9;:]*m")
_GO_MARKERS = ("=== RUN", "=== PAUSE", "=== CONT", "=== NAME", "--- FAIL:")


def without_colour(text):
    """Return text without its terminal colour codes."""
    return _COLOUR.sub("", text)


def error_text(failures):
    """Return the error that failures say, without colour codes.

    failures holds a (message, text) pair for each failure or error element
    of a test, in order. The error is empty when no line of it is left.
    """
    lines = []
    for message, text in failures:
        lines += _lines(without_colour(message), without_colour(text))
    while lines and not lines[0].strip():
        del lines[0]
    while lines and not lines[-1].strip():
        del lines[-1]
    return textwrap.dedent("\n".join(lines))


def _lines(message, text):
    """Return the lines of one failure or error element."""
    said = text.split("\n") if text else []
    # gotestsum's message, which says nothing, above go test's own lines.
    if message == "Failed":
        return [line for line in said if not line.startswith(_GO_MARKERS)]
    if message.strip("\n") in text:
        return said
    return [*message.split("\n"), *said]
