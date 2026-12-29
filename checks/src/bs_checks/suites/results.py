"""What a suite's run and its reports say about the suite."""

from dataclasses import dataclass

from bs_checks.suites.reports import Case


@dataclass(frozen=True)
class Result:
    """Whether a suite passed, what its line says and which tests failed.

    notes are the parts of the line after the suite's time, in order.
    unexplained says that the failed tests do not tell all that broke, so the
    end of the suite's output is to be shown.
    """

    passed: bool
    notes: tuple[str, ...]
    failed: tuple[Case, ...] = ()
    unexplained: bool = False


def not_started(reason):
    """Return the Result of a suite the system could not start."""
    return Result(False, (f"cannot be started: {reason}",))


def suite_result(reports, returncode):
    """Return the Result of a suite that ran to its end.

    reports holds a (file name, Cases) pair for each report, in name order,
    with None for the Cases of one that cannot be read. returncode is
    negative when a signal ended the suite.
    """
    cases = _without_silent_parents(
        [case for _, read in reports if read is not None for case in read]
    )
    failed = tuple(case for case in cases if case.error is not None)
    unreadable = [name for name, read in reports if read is None]
    cannot_read = tuple(
        f"its report {name} cannot be read" for name in unreadable[:1]
    )
    if failed:
        count = f"{len(failed)} of {len(cases)} tests failed"
        notes = (count, *_counts(cases), *cannot_read)
        return Result(False, notes, failed, unexplained=bool(cannot_read))
    if cannot_read:
        return Result(False, cannot_read, unexplained=True)
    if returncode != 0:
        reason = "no failed test in its report" if reports else "no report"
        signalled = ()
        if returncode < 0:
            signalled = (f"stopped by signal {-returncode}",)
        return Result(False, (reason, *signalled), unexplained=True)
    if not reports:
        return Result(True, ("no report",))
    if not cases:
        return Result(True, ("no tests in its report",))
    return Result(True, _counts(cases))


def _without_silent_parents(cases):
    """Leave out each test that says nothing and has a failed subtest.

    A subtest of a test is one of its class named `<its name>/...`; Go fails
    the parent of every subtest that fails.
    """
    parents = set()
    for case in cases:
        if case.error is not None:
            parts = case.name.split("/")
            parents.update(
                (case.class_name, "/".join(parts[:depth]))
                for depth in range(1, len(parts))
            )
    return [
        case
        for case in cases
        if case.error != "" or (case.class_name, case.name) not in parents
    ]


def _counts(cases):
    counts = (
        (sum(case.skipped for case in cases), "skipped"),
        (sum(case.flaky for case in cases), "flaky"),
    )
    return tuple(f"{count} {word}" for count, word in counts if count)
