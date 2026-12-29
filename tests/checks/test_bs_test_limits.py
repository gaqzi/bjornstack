"""bs-test holding a suite to the limits of .bjornstack/test-limits.toml.

A suite without both limits is held to the defaults, and the run says so.

Run through bs_checks.suites.main in a temporary repository. The times, the
load and the core count are passed in as data, and the suites are a few lines
of sh, so nothing here needs Nix.
"""

import os
import re
import sys
from io import StringIO
from pathlib import Path

import pytest

from bs_checks.suites import main
from checks.repos import write
from checks.suite_runs import (
    FAILED,
    FLAKY,
    PASSED,
    SKIPPED,
    Outcome,
    clock_of,
    fmt,
    report,
    run,
    screen,
    suite,
    ticking,
    under_last_lines,
)

pytestmark = pytest.mark.slow

ALL_PASSED = "script/test: all passed; full output in LOG"
GO_FAILED = "script/test: failed: go; full output in LOG"
SLOWEST = "slowest: p TestA 4.1 s, p TestB 3.0 s, p TestC 0.5 s"
NOT_BUSY = "load 3.1 < 16, on a 16 core machine"
BUSY = "load 33.3 > 16, on a 16 core machine"


def limits(text):
    write(".bjornstack/test-limits.toml", text)


def go_limits(warn=20, fail=35):
    limits(f"[go]\nwarn = {warn}\nfail = {fail}\n")


def case(name="TestA", time="4.1", class_name="p", result=PASSED):
    """A testcase of a JUnit report, with no time when time is None."""
    timed = "" if time is None else f' time="{time}"'
    return (
        f'<testcase classname="{class_name}" name="{name}"{timed}>'
        f"{result}</testcase>\n"
    )


def report_of(*cases):
    body = "".join(cases)
    return f"<testsuites><testsuite>\n{body}</testsuite></testsuites>\n"


# The slowest is not the first, so that the report's order is not enough.
THREE_TESTS = report_of(
    case("TestC", "0.5"), case("TestA", "4.1"), case("TestB", "3.0")
)


def loaded(value):
    """A load that reads as value, or cannot be read when value is None."""

    def load():
        if value is None:
            raise OSError("no load average")
        return value

    return load


def run_go(capfd, milliseconds, load=3.1):
    """Run main on a 16 core machine where go takes milliseconds."""
    got, _ = run(
        capfd,
        clock=clock_of(1200, milliseconds),
        load=loaded(load),
        cores=16,
        all_errors=True,
    )
    return got


def go_screen(line, *under, last=ALL_PASSED):
    return screen("script/fmt: ok (1.2 s)", line, *under, last)


@pytest.mark.parametrize(
    "milliseconds,load,line,under,last,status",
    [
        (20_049, 3.1, "go: ok (20.0 s)", (), ALL_PASSED, 0),
        (
            20_050,
            3.1,
            "go: ok (20.1 s)",
            (f"go: over budget (20.1 s > 20 s); {SLOWEST}; {NOT_BUSY}",),
            ALL_PASSED,
            0,
        ),
        (
            20_050,
            33.3,
            "go: ok (20.1 s)",
            (f"go: over budget (20.1 s > 20 s); {SLOWEST}; {BUSY}",),
            ALL_PASSED,
            0,
        ),
        (
            35_049,
            3.1,
            "go: ok (35.0 s)",
            (f"go: over budget (35.0 s > 20 s); {SLOWEST}; {NOT_BUSY}",),
            ALL_PASSED,
            0,
        ),
        (
            35_050,
            15.94,
            "go: FAILED (35.1 s)",
            (
                f"go: over budget (35.1 s > 35 s); {SLOWEST};"
                " load 15.9 < 16, on a 16 core machine",
            ),
            GO_FAILED,
            1,
        ),
        (
            35_050,
            15.95,
            "go: ok (35.1 s)",
            (
                f"go: over budget (35.1 s > 35 s); {SLOWEST};"
                " not failed: load 16.0 = 16, on a 16 core machine",
            ),
            ALL_PASSED,
            0,
        ),
        (
            35_050,
            33.3,
            "go: ok (35.1 s)",
            (
                f"go: over budget (35.1 s > 35 s); {SLOWEST};"
                f" not failed: {BUSY}",
            ),
            ALL_PASSED,
            0,
        ),
        (
            35_050,
            None,
            "go: FAILED (35.1 s)",
            (
                f"go: over budget (35.1 s > 35 s); {SLOWEST};"
                " load could not be read",
            ),
            GO_FAILED,
            1,
        ),
    ],
    ids=[
        "a time shown as warn is not over budget",
        "a time shown above warn is over budget and the suite ok",
        "over warn only, a busy machine says nothing of not failing",
        "a time shown as fail is only over warn",
        "a time shown above fail fails the suite below the core count",
        "a load shown as the core count keeps the suite ok",
        "a load above the core count keeps the suite ok",
        "a load that cannot be read counts as not busy",
    ],
)
def test_a_suite_whose_tests_all_pass_is_held_to_its_limits(
    milliseconds, load, line, under, last, status, capfd, project
):
    go_limits()
    suite("go", reports={"go.xml": THREE_TESTS})

    got = run_go(capfd, milliseconds, load)

    assert got == Outcome(status, go_screen(line, *under, last=last), "")


def test_a_failing_test_fails_the_suite_on_a_busy_machine_too(capfd, project):
    go_limits()
    failing = report_of(
        case("TestA", "4.1", result=FAILED),
        case("TestB", None),
        case("TestC", None),
    )
    suite("go", reports={"go.xml": failing}, ends="exit 1")

    got = run_go(capfd, 36_000, load=33.3)

    assert got == Outcome(
        1,
        go_screen(
            "go: FAILED (36.0 s), 1 of 3 tests failed",
            f"go: over budget (36.0 s > 35 s); slowest: p TestA 4.1 s; {BUSY}",
            "",
            "  p TestA",
            "    boom",
            "",
            last=GO_FAILED,
        ),
        "",
    )


@pytest.mark.parametrize(
    "load,line,under,last,status",
    [
        (
            3.1,
            "go: FAILED (36.0 s), no report",
            f"go: over budget (36.0 s > 35 s); {NOT_BUSY}",
            GO_FAILED,
            1,
        ),
        (
            33.3,
            "go: ok (36.0 s), no report",
            f"go: over budget (36.0 s > 35 s); not failed: {BUSY}",
            ALL_PASSED,
            0,
        ),
    ],
    ids=[
        "without a report no slowest is named and no last lines shown",
        "without a report a busy machine still keeps the suite ok",
    ],
)
def test_a_suite_without_a_report_is_held_to_its_limits(
    load, line, under, last, status, capfd, project
):
    go_limits()
    suite("go", body="echo go says")

    got = run_go(capfd, 36_000, load)

    assert got == Outcome(status, go_screen(line, under, last=last), "")


def test_a_suite_failed_only_by_its_limit_keeps_its_counts(capfd, project):
    go_limits()
    counted = report_of(
        case("TestA", "4.1", result=SKIPPED),
        case("TestB", "3.0", result=FLAKY),
    )
    suite("go", body="echo go says", reports={"go.xml": counted})

    got = run_go(capfd, 36_000)

    assert got == Outcome(
        1,
        go_screen(
            "go: FAILED (36.0 s), 1 skipped, 1 flaky",
            "go: over budget (36.0 s > 35 s);"
            f" slowest: p TestA 4.1 s, p TestB 3.0 s; {NOT_BUSY}",
            last=GO_FAILED,
        ),
        "",
    )


def test_a_suite_that_exits_1_with_no_failed_test_fails_on_a_busy_machine(
    capfd, project
):
    go_limits()
    suite("go", reports={"go.xml": THREE_TESTS}, ends="exit 1")

    got = run_go(capfd, 36_000, load=33.3)

    assert got == Outcome(
        1,
        go_screen(
            "go: FAILED (36.0 s), no failed test in its report; last lines:",
            f"go: over budget (36.0 s > 35 s); {SLOWEST}; {BUSY}",
            *under_last_lines("(it printed nothing)"),
            last=GO_FAILED,
        ),
        "",
    )


@pytest.mark.parametrize(
    "reports,slowest",
    [
        (
            {
                "a.xml": report_of(
                    case("TestD", "0.2"), case("TestA", "10.5")
                ),
                "b.xml": report_of(
                    case("TestC", "0.5"), case("TestB", "9.0")
                ),
            },
            "slowest: p TestA 10.5 s, p TestB 9.0 s, p TestC 0.5 s; ",
        ),
        (
            {
                "go.xml": report_of(
                    case("TestA", "2.0", class_name="q"),
                    case("TestB", "2.0"),
                    case("TestA", "2.0"),
                    case("TestC", "1.0"),
                )
            },
            "slowest: p TestA 2.0 s, p TestB 2.0 s, q TestA 2.0 s; ",
        ),
        (
            {
                "go.xml": report_of(
                    case("TestB", "4.14"), case("TestA", "4.06")
                )
            },
            "slowest: p TestA 4.1 s, p TestB 4.1 s; ",
        ),
        (
            {"go.xml": report_of(case("TestA", "2.05"))},
            "slowest: p TestA 2.1 s; ",
        ),
        (
            {
                "go.xml": report_of(
                    case("TestA", None),
                    case("TestB", ""),
                    case("TestC", "soon"),
                    case("TestD", "nan"),
                    case("TestE", "1.0"),
                )
            },
            "slowest: p TestE 1.0 s; ",
        ),
        (
            {
                "go.xml": report_of(
                    case("TestA", "1e-99999999999999999999"),
                    case("TestB", "1.0"),
                )
            },
            "slowest: p TestB 1.0 s; ",
        ),
        ({"go.xml": report_of(case("TestA", None))}, ""),
        (
            {"go.xml": report_of(case("TestA", "4.1", class_name=""))},
            "slowest: TestA 4.1 s; ",
        ),
        (
            {"go.xml": report_of(case("Test&#10;A", "4.1"))},
            "slowest: p Test\\nA 4.1 s; ",
        ),
        (
            {
                "go.xml": report_of(
                    case("TestA", "30"),
                    case("TestB", "4"),
                    case("TestC", "0"),
                )
            },
            "slowest: p TestA 30.0 s, p TestB 4.0 s, p TestC 0.0 s; ",
        ),
        (
            {
                "go.xml": report_of(
                    case("TestA", "inf"), case("TestB", "1.0")
                )
            },
            "slowest: p TestB 1.0 s; ",
        ),
    ],
    ids=[
        "the three slowest of all reports are named, slowest first",
        "tests with the same time are named by class and then name",
        "times shown the same are the same time",
        "a time is rounded as a decimal number, a half upwards",
        "a time that is missing or no number leaves its test out",
        "a time with an exponent too far below 0 leaves its test out",
        "with no time in the report no slowest is named",
        "a test without a class name is named by its name",
        "a character that cannot be printed is shown escaped",
        "a time written as a whole number is shown with its tenth",
        "an infinite time leaves its test out",
    ],
)
def test_the_over_budget_line_names_the_slowest_tests(
    reports, slowest, capfd, project
):
    go_limits()
    suite("go", reports=reports)

    got = run_go(capfd, 21_000)

    assert got == Outcome(
        0,
        go_screen(
            "go: ok (21.0 s)",
            f"go: over budget (21.0 s > 20 s); {slowest}{NOT_BUSY}",
        ),
        "",
    )


def test_a_time_too_long_for_its_tenth_still_gets_an_over_budget_line(
    capfd, project
):
    go_limits()
    suite("go", reports={"go.xml": report_of(case("TestA", "1e30"))})

    got = run_go(capfd, 21_000)

    # How such a time is written is not settled, so only its digits are read.
    start = f"go: over budget (21.0 s > 20 s); slowest: p TestA 1{'0' * 30}"
    lines = got.stdout.splitlines()
    assert (
        got.status,
        [line.startswith(start) for line in lines if "over budget" in line],
        got.stderr,
    ) == (0, [True], "")


@pytest.mark.parametrize(
    "warn,fail,milliseconds,line,under,last,status",
    [
        (
            "7.5",
            "7.5",
            9_400,
            "go: FAILED (9.4 s)",
            (f"go: over budget (9.4 s > 7.5 s); {SLOWEST}; {NOT_BUSY}",),
            GO_FAILED,
            1,
        ),
        (
            "7.55",
            "35",
            7_550,
            "go: ok (7.6 s)",
            (f"go: over budget (7.6 s > 7.55 s); {SLOWEST}; {NOT_BUSY}",),
            ALL_PASSED,
            0,
        ),
        ("7.55", "35", 7_549, "go: ok (7.5 s)", (), ALL_PASSED, 0),
    ],
    ids=[
        "warn equal to fail is accepted and 7.5 shown as it is",
        "a time shown above a limit that is not rounded is over it",
        "a time shown below a limit that is not rounded is not over it",
    ],
)
def test_a_limit_is_compared_as_shown(
    warn, fail, milliseconds, line, under, last, status, capfd, project
):
    go_limits(warn, fail)
    suite("go", reports={"go.xml": THREE_TESTS})

    got = run_go(capfd, milliseconds)

    assert got == Outcome(status, go_screen(line, *under, last=last), "")


def test_each_suite_has_its_own_limits_and_the_load_read_as_it_starts(
    capfd, project
):
    now = project.parent / "load"
    now.write_text("0.0")
    limits("[a]\nwarn = 5\nfail = 60\n\n[b]\nwarn = 10\nfail = 60\n")
    fmt(f"echo 33.3 > '{now}'")
    suite("a", body=f"echo 3.1 > '{now}'")
    suite("b", body=f"echo 99 > '{now}'")

    got, _ = run(
        capfd,
        clock=clock_of(1200, 6000, 11_000),
        load=lambda: float(now.read_text()),
        cores=16,
        all_errors=True,
    )

    assert got == Outcome(
        0,
        screen(
            "script/fmt: ok (1.2 s)",
            "a: ok (6.0 s), no report",
            f"a: over budget (6.0 s > 5 s); {BUSY}",
            "b: ok (11.0 s), no report",
            f"b: over budget (11.0 s > 10 s); {NOT_BUSY}",
            ALL_PASSED,
        ),
        "",
    )


def test_without_a_load_and_cores_the_machines_are_read(
    capfd, project, monkeypatch
):
    go_limits()
    suite("go")
    monkeypatch.setattr(os, "getloadavg", lambda: (33.3, 1.0, 1.0))
    monkeypatch.setattr(os, "cpu_count", lambda: 16)
    # What this process may use is not what the load covers.
    monkeypatch.setattr(os, "process_cpu_count", lambda: 2, raising=False)
    monkeypatch.setattr(os, "sched_getaffinity", lambda _: {0}, raising=False)

    got, _ = run(capfd, clock=clock_of(1200, 36_000), all_errors=True)

    assert got == Outcome(
        0,
        go_screen(
            "go: ok (36.0 s), no report",
            f"go: over budget (36.0 s > 35 s); not failed: {BUSY}",
        ),
        "",
    )


def no_limits(name):
    return (
        'Error: File ".bjornstack/test-limits.toml" does not set both warn and'
        f' fail for "{name}", so 30 s and 45 s are used. Set both.\n'
    )


def no_suite(name):
    return (
        'Error: File ".bjornstack/test-limits.toml" has limits for'
        f' "{name}", which is no suite in script/test.d/.\n'
    )


def run_elm(capfd, milliseconds):
    """Run main on a machine that is not busy, where elm takes milliseconds."""
    got, _ = run(
        capfd,
        clock=clock_of(1200, milliseconds),
        load=loaded(3.1),
        cores=16,
        all_errors=True,
    )
    return got


@pytest.mark.parametrize(
    "text",
    [None, "", "[elm]\nwarn = 10\n", "[elm]\nfail = 10\n"],
    ids=[
        "a suite with no limits file is said to have no limits",
        "a suite with no entry is said to have no limits",
        "a suite with only a warn gets both defaults",
        "a suite with only a fail gets both defaults",
    ],
)
def test_a_suite_without_both_limits_is_held_to_the_defaults_and_said(
    text, capfd, project
):
    if text is not None:
        limits(text)
    suite("elm", reports={"elm.xml": report(PASSED)})

    got = run_elm(capfd, 12_000)

    assert got == Outcome(
        0,
        screen("script/fmt: ok (1.2 s)", "elm: ok (12.0 s)", ALL_PASSED),
        no_limits("elm"),
    )


@pytest.mark.parametrize(
    "milliseconds,line,under,last,status",
    [
        (30_000, "elm: ok (30.0 s)", (), ALL_PASSED, 0),
        (
            30_100,
            "elm: ok (30.1 s)",
            (f"elm: over budget (30.1 s > 30 s); {SLOWEST}; {NOT_BUSY}",),
            ALL_PASSED,
            0,
        ),
        (
            45_000,
            "elm: ok (45.0 s)",
            (f"elm: over budget (45.0 s > 30 s); {SLOWEST}; {NOT_BUSY}",),
            ALL_PASSED,
            0,
        ),
        (
            45_100,
            "elm: FAILED (45.1 s)",
            (f"elm: over budget (45.1 s > 45 s); {SLOWEST}; {NOT_BUSY}",),
            "script/test: failed: elm; full output in LOG",
            1,
        ),
    ],
    ids=[
        "30 s is within the default warn",
        "above 30 s is over budget and the suite ok",
        "45 s is within the default fail",
        "above 45 s fails the suite",
    ],
)
def test_the_default_limits_hold(
    milliseconds, line, under, last, status, capfd, project
):
    suite("elm", reports={"elm.xml": THREE_TESTS})

    got = run_elm(capfd, milliseconds)

    assert got == Outcome(
        status,
        screen("script/fmt: ok (1.2 s)", line, *under, last),
        no_limits("elm"),
    )


def test_a_suite_that_was_not_named_is_still_said_to_have_no_limits(
    capfd, project
):
    ran = project.parent / "ran"
    go_limits()
    for name in ("elm", "go"):
        suite(name, body=f"echo {name} >> '{ran}'")

    got, _ = run(capfd, argv=["go"], all_errors=True)

    assert (got, ran.read_text()) == (
        Outcome(
            0,
            screen(
                "script/fmt: ok (1.2 s)",
                "go: ok (1.2 s), no report",
                "script/test: passed: go; full output in LOG",
            ),
            no_limits("elm"),
        ),
        "go\n",
    )


def test_an_entry_that_names_no_suite_is_said_and_the_run_goes_on(
    capfd, project
):
    limits("[go]\nwarn = 20\nfail = 35\n\n[old]\nwarn = 20\nfail = 35\n")
    suite("go")

    got = run_go(capfd, 1200)

    assert got == Outcome(
        0, go_screen("go: ok (1.2 s), no report"), no_suite("old")
    )


def test_the_errors_of_the_limits_come_in_order_before_all_of_stdout(
    project, monkeypatch
):
    # The entries are out of name order, and one of no suite has only a warn.
    limits(
        "[old]\nwarn = 1\n\n[go]\nwarn = 20\nfail = 35\n\n"
        "[css]\nwarn = 1\nfail = 2\n"
    )
    for name in ("node", "go", "elm"):
        suite(name)
    both = StringIO()

    with monkeypatch.context() as patched:
        patched.setattr(sys, "stdout", both)
        patched.setattr(sys, "stderr", both)
        main([], environ={"PATH": os.environ["PATH"]}, clock=ticking())

    printed = re.sub(r"tmp/test/\S+\.log", "LOG", both.getvalue())
    assert printed == (
        no_limits("elm")
        + no_limits("node")
        + no_suite("css")
        + no_suite("old")
        + screen(
            "script/fmt: ok (1.2 s)",
            "elm: ok (1.2 s), no report",
            "go: ok (1.2 s), no report",
            "node: ok (1.2 s), no report",
            ALL_PASSED,
        )
    )


def refused(capfd, project, argv=()):
    """Run main and return its Outcome and what it left behind."""
    ran = project.parent / "ran"
    fmt(f"echo fmt >> '{ran}'")
    suite("go", body=f"echo go >> '{ran}'")

    got, _ = run(
        capfd, argv=argv, load=loaded(3.1), cores=16, all_errors=True
    )

    return got, ran.exists(), Path("tmp").exists()


def mistake(said):
    return f'Error: File ".bjornstack/test-limits.toml" {said}'


@pytest.mark.parametrize(
    "text,said",
    [
        (
            "[go]\nwarn = 20\nfail = 0\n",
            'has a fail for "go" that is not a number above 0.',
        ),
        (
            '[go]\nwarn = "20"\nfail = 35\n',
            'has a warn for "go" that is not a number above 0.',
        ),
        (
            "[go]\nwarn = true\nfail = 35\n",
            'has a warn for "go" that is not a number above 0.',
        ),
        (
            "[go]\nwarn = 20\nfail = nan\n",
            'has a fail for "go" that is not a number above 0.',
        ),
        (
            "[go]\nwarn = 36\nfail = 35\n",
            'has a warn for "go" that is above its fail.',
        ),
        ("[go]\nwarn = 20\nmax = 35\n", 'has the unknown key "max" for "go".'),
        ("go = 20\n", 'has a "go" that is not a table.'),
        (
            "[go]\nwarn = -1\nfail = 35\n",
            'has a warn for "go" that is not a number above 0.',
        ),
        (
            "[go]\nwarn = 0.0\nfail = 35\n",
            'has a warn for "go" that is not a number above 0.',
        ),
        (
            "[go]\nwarn = 0\n",
            'has a warn for "go" that is not a number above 0.',
        ),
    ],
    ids=[
        "a fail of 0 is refused",
        "a warn written as text is refused",
        "a warn that is true is no number",
        "a fail that is nan is no number",
        "a warn above its fail is refused",
        "an unknown key is refused",
        "a suite's entry that is not a table is refused",
        "a warn below 0 is refused",
        "a warn of 0.0 is refused",
        "a warn of 0 is refused without a fail",
    ],
)
def test_a_broken_limits_file_runs_nothing(text, said, capfd, project):
    limits(text)

    assert refused(capfd, project) == (
        Outcome(2, "", f"{mistake(said)}\n"),
        False,
        False,
    )


@pytest.mark.parametrize(
    "content,starts,holds",
    [
        (b"# caf\xe9\n", mistake("is not UTF-8."), ""),
        (b"[go]\nnot TOML\n", mistake("is not TOML: "), "line 2"),
        (
            b"[go]\nwarn = 1e99999999999999999999\nfail = 35\n",
            mistake("holds a value that cannot be read."),
            "",
        ),
        (
            # 4,301 digits, one more than Python reads.
            b"[go]\nwarn = 1" + b"0" * 4300 + b"\nfail = 35\n",
            mistake("holds a value that cannot be read."),
            "",
        ),
        (
            b"deep = " + b"[" * 100_000 + b"]" * 100_000 + b"\n",
            mistake("holds a value that cannot be read."),
            "",
        ),
    ],
    ids=[
        "a file that is not UTF-8 is refused",
        "a file that is not TOML is refused with the line",
        "a decimal whose exponent is too large is refused",
        "an integer of too many digits is refused",
        "arrays nested too deep are refused",
    ],
)
def test_a_limits_file_that_cannot_be_parsed_runs_nothing(
    content, starts, holds, capfd, project
):
    Path(".bjornstack").mkdir()
    Path(".bjornstack/test-limits.toml").write_bytes(content)

    got, ran, logged = refused(capfd, project)

    assert (
        got.status,
        got.stdout,
        [
            (line.startswith(starts), holds in line)
            for line in got.stderr.splitlines()
        ],
        ran,
        logged,
    ) == (2, "", [(True, True)], False, False)


def test_a_limits_file_that_cannot_be_read_runs_nothing(capfd, project):
    Path(".bjornstack/test-limits.toml").mkdir(parents=True)

    assert refused(capfd, project) == (
        Outcome(2, "", f"{mistake('cannot be read: Is a directory.')}\n"),
        False,
        False,
    )


@pytest.mark.parametrize(
    "text,argv,errors",
    [
        (
            "go = 20\n[elm]\nwarn = 0\nmax = 1\nfail = 35\n",
            [],
            [
                mistake('has a "go" that is not a table.'),
                mistake('has a warn for "elm" that is not a number above 0.'),
                mistake('has the unknown key "max" for "elm".'),
            ],
        ),
        (
            "go = 20\n",
            ["css"],
            [
                'Error: No suite "css". The suites are: go.',
                mistake('has a "go" that is not a table.'),
            ],
        ),
        (
            "[old]\nwarn = 1\nfail = 2\n",
            ["css"],
            ['Error: No suite "css". The suites are: go.'],
        ),
    ],
    ids=[
        "each mistake of the file gets a line",
        "the file's mistakes are said with the other mistakes",
        "a run that cannot start says nothing of defaults or unused entries",
    ],
)
def test_every_mistake_is_said_before_anything_runs(
    text, argv, errors, capfd, project
):
    limits(text)

    got, ran, logged = refused(capfd, project, argv)

    assert (
        got.status,
        got.stdout,
        sorted(got.stderr.splitlines()),
        ran,
        logged,
    ) == (2, "", sorted(errors), False, False)
