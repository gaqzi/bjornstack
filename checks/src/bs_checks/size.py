"""Which files are too long, decided from their bytes."""

_MAX_LINES = 2000
# git calls a file binary when it has a NUL byte this early.
_BINARY_PROBE_BYTES = 8000
_ADVICE = (
    f"This file is over {_MAX_LINES:,} lines. Before moving anything, work out"
    " why it is this long: is an abstraction missing, or is it doing several"
    " jobs?\n"
    "\n"
    "Then put the things that change together in one place. The file's git"
    " history shows what has changed together so far. Where one change would"
    " still touch several files, propose the refactoring that would bring it"
    " into one."
)


def size_report(content, on_main):
    """Return why a file is refused for its length, or None when it passes.

    content is the file's bytes now, and on_main its bytes on main, or None
    when main does not have it. A file is refused when it is not binary, is
    over the line limit and has more lines than on main. Lines are counted as
    `wc -l` counts them. The text returned follows the file's name in the
    error message.
    """
    if b"\0" in content[:_BINARY_PROBE_BYTES]:
        return None
    lines = content.count(b"\n")
    if lines <= _MAX_LINES:
        return None
    if on_main is None:
        return f"has {lines:,} lines.\n{_ADVICE}"
    lines_on_main = on_main.count(b"\n")
    if lines <= lines_on_main:
        return None
    return f"has {lines:,} lines, up from {lines_on_main:,} on main.\n{_ADVICE}"
