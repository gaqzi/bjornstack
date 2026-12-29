"""The lines bs-test prints."""

from bs_checks.suites.errors import without_colour

# How many lines of a long error are shown from its start and from its end.
_LINES_KEPT = 10
_LINE_LENGTH = 200
# How many lines of an output are shown from its end.
_LAST_LINES = 20


def printable(text):
    """Return text with each non-printable character as repr writes it."""
    return "".join(c if c.isprintable() else repr(c)[1:-1] for c in text)


def first_line(log):
    return f"script/test: full output in {log}"


def shown_seconds(milliseconds):
    """Return the time as the screen shows it, such as "6.8"."""
    # Tenths of a second, with a half rounded upwards.
    tenths = (milliseconds + 50) // 100
    return f"{tenths // 10}.{tenths % 10}"


def check_line(name, passed, milliseconds, notes=()):
    """Return the line of script/fmt or of a suite that has ended."""
    said = "ok" if passed else "FAILED"
    line = f"{name}: {said} ({shown_seconds(milliseconds)} s)"
    return printable(", ".join((line, *notes)))


def over_budget_line(name, milliseconds, overrun, slowest):
    """Return the line that goes under a suite's when it is over a limit.

    overrun is the suite's Overrun and slowest its _slowest_tests.
    """
    seconds = shown_seconds(milliseconds)
    parts = [f"{name}: over budget ({seconds} s > {overrun.limit:f} s)"]
    if slowest:
        tests = ", ".join(f"{_name(case)} {took:f} s" for case, took in slowest)
        parts.append(f"slowest: {tests}")
    parts.append(_load_part(overrun))
    return printable("; ".join(parts))


def _load_part(overrun):
    if overrun.load is None:
        return "load could not be read"
    sign = "<"
    if overrun.load >= overrun.cores:
        sign = "=" if overrun.load == overrun.cores else ">"
    excused = "not failed: " if overrun.excused else ""
    return (
        f"{excused}load {overrun.load:f} {sign} {overrun.cores},"
        f" on a {overrun.cores} core machine"
    )


def ended_lines(line, failed_tests, output, log, over_line=None):
    """Return all that is printed when script/fmt or a suite has ended.

    line is its check_line and failed_tests the lines of its failed tests.
    output is what it printed when the end of that is to be shown, else None,
    and log the path of the log, which holds all of it. over_line is a suite's
    over_budget_line, None when it is within its limits.
    """
    under = [] if over_line is None else [over_line]
    if output is None:
        return [line, *under, *failed_tests]
    last = _last_lines(output, log)
    if failed_tests:
        return [line, *under, *failed_tests, "  last lines:", *last]
    return [f"{line}; last lines:", *under, *last]


def _last_lines(output, log):
    lines = without_colour(output).split("\n")
    while lines and not lines[-1].strip():
        del lines[-1]
    shown = [_shown_line(line) for line in lines[-_LAST_LINES:]]
    return [
        "",
        *(f"    {line}" for line in shown or ["(it printed nothing)"]),
        "",
        printable(f"  full output in {log}"),
        "",
    ]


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


def unknown_suite(name, suites):
    """Return the mistake of asking for name, which is none of suites."""
    return f'No suite "{name}". The suites are: {", ".join(suites)}.'


def last_line(failed, named, log):
    """Return the last line of a run in which the names in failed failed.

    named holds the suites that ran because they were named, and is empty when
    none was.
    """
    said = f"passed: {', '.join(named)}" if named else "all passed"
    if failed:
        said = f"failed: {', '.join(failed)}"
    return printable(f"script/test: {said}; full output in {log}")


def stopped_line(log):
    return f"script/test: stopped; full output in {log}"
