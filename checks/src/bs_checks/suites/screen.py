"""The lines bs-test prints."""

# How many lines of a long error are shown from its start and from its end.
_LINES_KEPT = 10
_LINE_LENGTH = 200


def printable(text):
    """Return text with each non-printable character as repr writes it."""
    return "".join(c if c.isprintable() else repr(c)[1:-1] for c in text)


def first_line(log):
    return f"script/test: full output in {log}"


def check_line(name, passed, milliseconds, notes=()):
    """Return the line of script/fmt or of a suite that has ended."""
    said = "ok" if passed else "FAILED"
    # Tenths of a second, with a half rounded upwards.
    tenths = (milliseconds + 50) // 100
    line = f"{name}: {said} ({tenths // 10}.{tenths % 10} s)"
    return printable(", ".join((line, *notes)))


def failed_test_lines(cases, places, log):
    """Return the lines that show each failed test under its suite's.

    places holds where each of cases is, empty when not known. A long error
    or line is cut, and the log at log is named as holding all of it.
    """
    lines = []
    for case, place in zip(cases, places, strict=True):
        title = "   ".join(part for part in (_name(case), place) if part)
        lines += ["", f"  {_escaped(title)}"]
        lines += [f"    {line}" for line in _shown_error(case.error, log)]
    return [*lines, ""] if lines else []


def logged_failures(cases):
    """Return the text that holds the whole error of each failed test."""
    lines = []
    for case in cases:
        lines += ["", f"  {_name(case)}"]
        lines += [f"    {line}" for line in case.error.split("\n")]
    return "".join(f"{line}\n" for line in lines)


def _name(case):
    return " ".join(part for part in (case.class_name, case.name) if part)


def _shown_error(error, log):
    lines = error.split("\n") if error else ["(no error text)"]
    over = len(lines) - 2 * _LINES_KEPT
    if over > 0:
        cut = f"... {over} lines cut; all of it in {log}"
        lines = [*lines[:_LINES_KEPT], cut, *lines[-_LINES_KEPT:]]
    return [_shown_line(line) for line in lines]


def _shown_line(line):
    if len(line) <= _LINE_LENGTH:
        return _escaped(line)
    return f"{_escaped(line[:_LINE_LENGTH])}..."


def _escaped(text):
    """Return text as printable does, with its tabs kept."""
    return "\t".join(printable(part) for part in text.split("\t"))


def last_line(failed, log):
    """Return the last line of a run in which the names in failed failed."""
    said = "all passed"
    if failed:
        said = f"failed: {', '.join(failed)}"
    return printable(f"script/test: {said}; full output in {log}")


def stopped_line(log):
    return f"script/test: stopped; full output in {log}"
