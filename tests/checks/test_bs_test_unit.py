"""bs-test, run through bs_checks.suites.main in a temporary repository.

The suites and script/fmt are a few lines of sh, so nothing here needs Nix.
The stop tests run main in a child process, to send it a real signal.
"""

import contextlib
import os
import re
import resource
import shutil
import signal
import subprocess
import sys
import tempfile
import time
from dataclasses import dataclass
from datetime import UTC, datetime
from pathlib import Path

import pytest

from bs_checks.suites import main
from checks.repos import git, write
from checks.suite_runs import (
    ERRORED,
    FAILED,
    FLAKY,
    LOG_LINE,
    PASSED,
    SKIPPED,
    Outcome,
    clock_of,
    executable,
    fmt,
    report,
    run,
    screen,
    suite,
    ticking,
    under_last_lines,
    without_no_limits,
)

pytestmark = pytest.mark.slow

SOURCE = Path(__file__).resolve().parents[2] / "checks" / "src"
NOTHING_PRINTED = under_last_lines("(it printed nothing)")


def test_version_prints_the_name_and_the_version(capfd, repo):
    status = main(["--version"], version="abc123")

    printed = capfd.readouterr()
    assert Outcome(status, printed.out, printed.err) == Outcome(
        0, "bs-test abc123\n", ""
    )


def test_the_screen_of_a_run_has_results_by_name_and_only_broken_output(
    capfd, project
):
    fmt("echo formatting")
    suite(
        "node",
        body="echo node says",
        reports={"node.xml": report(SKIPPED, SKIPPED, SKIPPED, FLAKY)},
    )
    suite(
        "go",
        body="echo go says >&2",
        reports={"go.xml": report(PASSED, PASSED)},
        ends="exit 1",
    )
    suite("elm", body="echo elm says", reports={"elm.xml": report(PASSED)})

    got, _ = run(capfd, clock=clock_of(1200, 6800, 9400, 8100))

    assert got == Outcome(
        1,
        screen(
            "script/fmt: ok (1.2 s)",
            "elm: ok (6.8 s)",
            "go: FAILED (9.4 s), no failed test in its report; last lines:",
            *under_last_lines("go says"),
            "node: ok (8.1 s), 3 skipped, 1 flaky",
            "script/test: failed: go; full output in LOG",
        ),
        "",
    )


def test_a_suites_lines_are_printed_before_the_next_suite_runs(
    project, monkeypatch
):
    printed = project.parent / "printed"
    seen_by_b = project.parent / "seen"
    suite("a", reports={"a.xml": report(FAILED)}, ends="exit 1")
    suite("b", body=f"cp '{printed}' '{seen_by_b}'")

    with printed.open("w") as stdout, monkeypatch.context() as patched:
        patched.setattr(sys, "stdout", stdout)
        main([], environ={"PATH": os.environ["PATH"]}, clock=ticking())

    seen = seen_by_b.read_text()
    assert LOG_LINE.sub("script/test: full output in LOG\n", seen) == screen(
        "script/fmt: ok (1.2 s)",
        "a: FAILED (1.2 s), 1 of 1 tests failed",
        "",
        "  shop test_0",
        "    boom",
        "",
    )


@pytest.mark.parametrize(
    "reports,ends,line,status",
    [
        (
            {"go.xml": report(PASSED, PASSED, PASSED)},
            "exit 0",
            "go: ok (9.4 s)",
            0,
        ),
        (
            {"go.xml": report()},
            "exit 0",
            "go: ok (9.4 s), no tests in its report",
            0,
        ),
        ({}, "exit 0", "go: ok (9.4 s), no report", 0),
        (
            {"go.txt": report(FAILED)},
            "exit 0",
            "go: ok (9.4 s), no report",
            0,
        ),
        (
            {"go.xml": report(PASSED, SKIPPED)},
            "exit 0",
            "go: ok (9.4 s), 1 skipped",
            0,
        ),
        (
            {"go.xml": report(PASSED, FLAKY)},
            "exit 0",
            "go: ok (9.4 s), 1 flaky",
            0,
        ),
        (
            {"go.xml": report(PASSED, FAILED, PASSED)},
            "exit 0",
            "go: FAILED (9.4 s), 1 of 3 tests failed",
            1,
        ),
        (
            {"go.xml": report(PASSED, ERRORED)},
            "exit 1",
            "go: FAILED (9.4 s), 1 of 2 tests failed",
            1,
        ),
        (
            {"go.xml": report(FAILED, SKIPPED, FLAKY)},
            "exit 1",
            "go: FAILED (9.4 s), 1 of 3 tests failed, 1 skipped, 1 flaky",
            1,
        ),
        (
            {"a.xml": report(FAILED, PASSED), "b.xml": report(FAILED)},
            "exit 1",
            "go: FAILED (9.4 s), 2 of 3 tests failed",
            1,
        ),
        (
            {"go.xml": report(PASSED, PASSED, PASSED)},
            "exit 1",
            "go: FAILED (9.4 s), no failed test in its report; last lines:",
            1,
        ),
        ({}, "exit 1", "go: FAILED (9.4 s), no report; last lines:", 1),
        (
            {"go.xml": ""},
            "exit 0",
            "go: FAILED (9.4 s), its report go.xml cannot be read;"
            " last lines:",
            1,
        ),
        (
            {"go.xml": "<html></html>\n"},
            "exit 0",
            "go: FAILED (9.4 s), its report go.xml cannot be read;"
            " last lines:",
            1,
        ),
        (
            {"b.xml": "", "a.xml": ""},
            "exit 1",
            "go: FAILED (9.4 s), its report a.xml cannot be read; last lines:",
            1,
        ),
        (
            {"a.xml": report(FAILED, PASSED, PASSED), "b.xml": ""},
            "exit 1",
            "go: FAILED (9.4 s), 1 of 3 tests failed,"
            " its report b.xml cannot be read",
            1,
        ),
        (
            {"a.xml": report(FAILED, SKIPPED), "b.xml": ""},
            "exit 1",
            "go: FAILED (9.4 s), 1 of 2 tests failed, 1 skipped,"
            " its report b.xml cannot be read",
            1,
        ),
        (
            {},
            "kill -9 $$",
            "go: FAILED (9.4 s), no report, stopped by signal 9; last lines:",
            1,
        ),
        (
            {"go.xml": report(PASSED)},
            "kill -15 $$",
            "go: FAILED (9.4 s), no failed test in its report,"
            " stopped by signal 15; last lines:",
            1,
        ),
        (
            {"go.xml": report(FAILED)},
            "kill -9 $$",
            "go: FAILED (9.4 s), 1 of 1 tests failed",
            1,
        ),
        (
            {"go.xml": ""},
            "kill -9 $$",
            "go: FAILED (9.4 s), its report go.xml cannot be read;"
            " last lines:",
            1,
        ),
    ],
    ids=[
        "a suite whose tests passed is ok",
        "a report with no test is said to hold none",
        "a suite that wrote no report is ok and said to have none",
        "a file not named .xml is no report",
        "skipped tests are counted on an ok suite",
        "flaky tests pass and are counted",
        "a failed test fails a suite that exits 0",
        "a test with an error element is a failed test",
        "a failed suite also counts its skipped and flaky tests",
        "the tests of all reports are counted together",
        "an exit of 1 with all tests passed fails the suite",
        "an exit of 1 with no report fails the suite",
        "an empty report cannot be read",
        "XML that is not JUnit cannot be read",
        "of several unreadable reports the first by file name is named",
        "failed tests come before an unreadable report in the reason",
        "skipped tests come before an unreadable report in the reason",
        "a signal that ended a suite with no report is named",
        "a signal that ended a suite with passed tests is named",
        "failed tests leave the signal out",
        "an unreadable report leaves the signal out",
    ],
)
def test_a_suites_line_says_its_result(
    reports, ends, line, status, capfd, project
):
    suite("go", reports=reports, ends=ends)

    got, _ = run(capfd, clock=clock_of(1200, 9400))

    lines = got.stdout.splitlines()
    assert (
        [printed for printed in lines if printed.startswith("go: ")],
        got.status,
    ) == ([line], status)


def test_a_suite_that_cannot_be_started_fails_and_the_next_still_runs(
    capfd, project
):
    executable("script/test.d/a", "#!/nonexistent/sh\n")
    suite("b")

    got, _ = run(capfd)

    assert got == Outcome(
        1,
        screen(
            "script/fmt: ok (1.2 s)",
            "a: FAILED (1.2 s), cannot be started: No such file or directory",
            "b: ok (1.2 s), no report",
            "script/test: failed: a; full output in LOG",
        ),
        "",
    )


def test_a_reports_folder_that_cannot_be_removed_does_not_end_the_run(
    capfd, project, monkeypatch
):
    # What is left behind goes where pytest cleans up.
    monkeypatch.setattr(tempfile, "tempdir", str(project.parent))
    # A file where the folder was cannot be removed as a folder.
    suite("a", body='rmdir "$reports" && : > "$reports"')
    suite("b")

    got, _ = run(capfd)

    assert got == Outcome(
        0,
        screen(
            "script/fmt: ok (1.2 s)",
            "a: ok (1.2 s), no report",
            "b: ok (1.2 s), no report",
            "script/test: all passed; full output in LOG",
        ),
        "",
    )


@pytest.mark.parametrize(
    "names,ran,lines",
    [
        (
            ["go"],
            "fmt\ngo\n",
            (
                "script/fmt: ok (1.2 s)",
                "go: ok (1.2 s), no report",
                "script/test: passed: go; full output in LOG",
            ),
        ),
        (
            ["node", "elm"],
            "fmt\nelm\nnode\n",
            (
                "script/fmt: ok (1.2 s)",
                "elm: ok (1.2 s), no report",
                "node: ok (1.2 s), no report",
                "script/test: passed: elm, node; full output in LOG",
            ),
        ),
        (
            ["go", "go"],
            "fmt\ngo\n",
            (
                "script/fmt: ok (1.2 s)",
                "go: ok (1.2 s), no report",
                "script/test: passed: go; full output in LOG",
            ),
        ),
        (
            [],
            "fmt\nelm\ngo\nnode\n",
            (
                "script/fmt: ok (1.2 s)",
                "elm: ok (1.2 s), no report",
                "go: ok (1.2 s), no report",
                "node: ok (1.2 s), no report",
                "script/test: all passed; full output in LOG",
            ),
        ),
    ],
    ids=[
        "a named suite runs alone",
        "named suites run in name order, not the order given",
        "a suite named twice runs once",
        "with no names every suite runs and all passed",
    ],
)
def test_only_the_named_suites_run_after_script_fmt(
    names, ran, lines, capfd, project
):
    ran_in = project.parent / "ran"
    ran_in.write_text("")
    fmt(f"echo fmt >> '{ran_in}'")
    for name in ("elm", "go", "node"):
        suite(name, body=f"echo {name} >> '{ran_in}'")

    got, _ = run(capfd, argv=names)

    assert (got, ran_in.read_text()) == (Outcome(0, screen(*lines), ""), ran)


@pytest.mark.parametrize(
    "argv,fmt_ends,suite_ends,lines,status",
    [
        (
            [],
            "exit 1",
            {"a": "exit 0"},
            (
                "script/fmt: FAILED (1.2 s); last lines:",
                *NOTHING_PRINTED,
                "a: ok (1.2 s), no report",
                "script/test: failed: script/fmt; full output in LOG",
            ),
            1,
        ),
        (
            [],
            "exit 0",
            {"a": "exit 1", "b": "exit 0", "c": "exit 1"},
            (
                "script/fmt: ok (1.2 s)",
                "a: FAILED (1.2 s), no report; last lines:",
                *NOTHING_PRINTED,
                "b: ok (1.2 s), no report",
                "c: FAILED (1.2 s), no report; last lines:",
                *NOTHING_PRINTED,
                "script/test: failed: a, c; full output in LOG",
            ),
            1,
        ),
        (
            [],
            "exit 1",
            {"a": "exit 1"},
            (
                "script/fmt: FAILED (1.2 s); last lines:",
                *NOTHING_PRINTED,
                "a: FAILED (1.2 s), no report; last lines:",
                *NOTHING_PRINTED,
                "script/test: failed: script/fmt, a; full output in LOG",
            ),
            1,
        ),
        (
            ["go"],
            "exit 0",
            {"elm": "exit 1", "go": "exit 1"},
            (
                "script/fmt: ok (1.2 s)",
                "go: FAILED (1.2 s), no report; last lines:",
                *NOTHING_PRINTED,
                "script/test: failed: go; full output in LOG",
            ),
            1,
        ),
    ],
    ids=[
        "a failing script/fmt is named and the suites still run",
        "a failing suite does not stop the suites after it",
        "script/fmt is named first among what failed",
        "a named suite that fails is the one named as failed",
    ],
)
def test_the_last_line_names_what_failed(
    argv, fmt_ends, suite_ends, lines, status, capfd, project
):
    fmt(fmt_ends)
    for name, ends in suite_ends.items():
        suite(name, ends=ends)

    got, _ = run(capfd, argv=argv)

    assert got == Outcome(status, screen(*lines), "")


@pytest.mark.parametrize(
    "milliseconds,shown",
    [(0, "0.0"), (1249, "1.2"), (1250, "1.3"), (61_000, "61.0")],
    ids=[
        "no time at all is shown as 0.0",
        "less than a half is rounded down",
        "a half is rounded upwards",
        "over a minute stays in seconds",
    ],
)
def test_a_time_is_rounded_to_a_tenth_of_a_second(
    milliseconds, shown, capfd, project
):
    suite("a")

    got, _ = run(capfd, clock=clock_of(milliseconds, 0))

    assert got.stdout.splitlines()[1] == f"script/fmt: ok ({shown} s)"


@pytest.mark.parametrize(
    "body,logged",
    [
        (
            "echo vetting\necho warned >&2\nprintf 'no newline'",
            "vetting\nwarned\nno newline\n",
        ),
        (
            "echo vetting\necho from go | tee /dev/stderr",
            "vetting\nfrom go\nfrom go\n",
        ),
        ("echo vetting\necho again > /dev/stdout", "vetting\nagain\n"),
    ],
    ids=[
        "both streams are logged and an unended line is ended",
        "a suite that tees to /dev/stderr erases nothing",
        "a suite that writes to /dev/stdout erases nothing",
    ],
)
def test_the_log_holds_all_that_was_printed_under_a_heading_for_each(
    body, logged, capfd, project
):
    fmt("echo formatting\necho fmt complains >&2")
    suite("go", body=body)
    suite("node", body="echo testing", ends="exit 1")

    _, log = run(capfd)

    assert log.read_text() == (
        "== script/fmt\nformatting\nfmt complains\n"
        f"== go\n{logged}"
        "== node\ntesting\n"
    )


def test_a_suite_that_empties_the_log_file_does_not_end_the_run(
    capfd, project
):
    suite("a", body='for log in tmp/test/*.log; do : > "$log"; done')
    suite("b")

    got, _ = run(capfd)

    assert got == Outcome(
        0,
        screen(
            "script/fmt: ok (1.2 s)",
            "a: ok (1.2 s), no report",
            "b: ok (1.2 s), no report",
            "script/test: all passed; full output in LOG",
        ),
        "",
    )


def test_two_runs_right_after_each_other_write_a_log_each(capfd, project):
    suite("a", body="echo ran")

    _, first = run(capfd)
    _, second = run(capfd)

    assert sorted(Path("tmp/test").glob("*.log")) == sorted([first, second])


@pytest.mark.parametrize(
    "zone",
    ["EAST-14", "WEST+12"],
    ids=[
        "east of UTC the log is named for the UTC time",
        "west of UTC the log is named for the UTC time",
    ],
)
def test_the_logs_name_holds_the_utc_time(zone, capfd, project, monkeypatch):
    suite("a")
    before = datetime.now(UTC).replace(microsecond=0)
    try:
        monkeypatch.setenv("TZ", zone)
        time.tzset()
        _, log = run(capfd)
    finally:
        monkeypatch.undo()
        time.tzset()
    after = datetime.now(UTC)

    named = datetime.strptime(log.name.split(".")[0], "%Y%m%dT%H%M%SZ")
    assert before <= named.replace(tzinfo=UTC) <= after


def test_git_status_shows_nothing_of_the_logs(capfd, project):
    suite("a")

    run(capfd)

    shown = git("status", "--porcelain", "--untracked-files=all")
    assert [line for line in shown.splitlines() if "tmp/" in line] == []


def test_a_log_that_cannot_be_made_ends_the_run_before_script_fmt(
    capfd, project
):
    ran = project.parent / "ran"
    fmt(f"echo fmt >> '{ran}'")
    suite("a", body=f"echo a >> '{ran}'")
    write("tmp", "a file where the folder should be\n")

    got, _ = run(capfd, all_errors=True)

    lines = got.stderr.splitlines()
    assert (
        got.status,
        got.stdout,
        lines[:1],
        [(line.startswith("Error: "), "tmp/test" in line) for line in lines[1:]],
        ran.exists(),
    ) == (
        2,
        "",
        [
            'Error: File ".bjornstack/test-limits.toml" does not set both warn'
            ' and fail for "a", so 30 s and 45 s are used. Set both.'
        ],
        [(True, True)],
        False,
    )


def test_without_git_on_path_the_run_ends_before_script_fmt(capfd, project):
    ran = project.parent / "ran"
    fmt(f"echo fmt >> '{ran}'")
    suite("a", body=f"echo a >> '{ran}'")

    got, _ = run(capfd, environ={"PATH": str(project.parent / "no-programs")})

    assert (
        got.status,
        got.stdout,
        [
            (line.startswith("Error: git "), "No such file" in line)
            for line in got.stderr.splitlines()
        ],
        ran.exists(),
        Path("tmp").exists(),
    ) == (2, "", [(True, True)], False, False)


def not_executable(name):
    Path(name).chmod(0o644)


def only_keep():
    shutil.rmtree("script/test.d")
    write("script/test.d/.keep", "")


def no_fmt_and_a_suite_not_executable():
    os.remove("script/fmt")
    not_executable("script/test.d/go")


@pytest.mark.parametrize(
    "mistake,argv,message",
    [
        (
            lambda: None,
            ["go", "css"],
            'Error: No suite "css". The suites are: elm, go, node.',
        ),
        (
            lambda: None,
            ["--target=go"],
            'Error: No suite "--target=go". The suites are: elm, go, node.',
        ),
        (
            lambda: None,
            ["script/test.d/go"],
            'Error: No suite "script/test.d/go".'
            " The suites are: elm, go, node.",
        ),
        (
            lambda: None,
            ["rust", "css"],
            'Error: No suite "rust". The suites are: elm, go, node.\n'
            'Error: No suite "css". The suites are: elm, go, node.',
        ),
        (
            lambda: os.remove("script/fmt"),
            ["css"],
            'Error: No suite "css". The suites are: elm, go, node.\n'
            'Error: File "script/fmt" does not exist or is not executable.',
        ),
        (
            lambda: shutil.rmtree("script/test.d"),
            [],
            'Error: File "script/test.d" holds no suite.',
        ),
        (only_keep, [], 'Error: File "script/test.d" holds no suite.'),
        (
            lambda: not_executable("script/test.d/go"),
            [],
            'Error: File "script/test.d/go" is not executable.',
        ),
        (
            lambda: os.remove("script/fmt"),
            [],
            'Error: File "script/fmt" does not exist or is not executable.',
        ),
        (
            lambda: not_executable("script/fmt"),
            [],
            'Error: File "script/fmt" does not exist or is not executable.',
        ),
        (
            no_fmt_and_a_suite_not_executable,
            [],
            'Error: File "script/fmt" does not exist or is not executable.\n'
            'Error: File "script/test.d/go" is not executable.',
        ),
    ],
    ids=[
        "a name that is no suite runs nothing, not even the suite named",
        "an option is no suite",
        "a suite's path is no suite",
        "each unknown name gets a line, in the order given",
        "unknown names are said before the other mistakes",
        "a project with no script/test.d/ has no suite",
        "a script/test.d/ holding only .keep has no suite",
        "a suite that is not executable stops the run",
        "a project with no script/fmt is refused",
        "a script/fmt that is not executable is refused",
        "two mistakes are each said on a line of their own",
    ],
)
def test_a_run_that_cannot_start_runs_nothing(
    mistake, argv, message, capfd, project
):
    ran = project.parent / "ran"
    fmt(f"echo fmt >> '{ran}'")
    for name in ("elm", "go", "node"):
        suite(name, body=f"echo {name} >> '{ran}'")
    mistake()

    got, _ = run(capfd, argv=argv, all_errors=True)

    assert (got, ran.exists(), Path("tmp").exists()) == (
        Outcome(2, "", f"{message}\n"),
        False,
        False,
    )


def test_subfolders_and_dot_names_in_script_test_d_are_not_suites(
    capfd, project
):
    suite("a")
    suite(".hidden", ends="exit 1")
    suite("lib/helper", ends="exit 1")

    got, _ = run(capfd)

    assert got == Outcome(
        0,
        screen(
            "script/fmt: ok (1.2 s)",
            "a: ok (1.2 s), no report",
            "script/test: all passed; full output in LOG",
        ),
        "",
    )


@pytest.mark.parametrize(
    "ci,fmt_sees,arguments",
    [
        ({}, "unset", ["--reports=<dir>"]),
        ({"CI": ""}, "", ["--reports=<dir>"]),
        ({"CI": "true"}, "true", ["--reports=<dir>", "--keep-going"]),
        ({"CI": "0"}, "0", ["--reports=<dir>", "--keep-going"]),
    ],
    ids=[
        "with CI unset a suite only gets the reports folder",
        "CI set to the empty string counts as unset",
        "with CI set a suite is also told to keep going",
        "CI set to 0 is set",
    ],
)
def test_script_fmt_gets_ci_and_a_suite_its_flags(
    ci, fmt_sees, arguments, capfd, project
):
    seen = project.parent
    fmt(f"echo \"${{CI-unset}}\" > '{seen}/ci'")
    suite("a", body=f"printf '%s\\n' \"$@\" > '{seen}/arguments'")

    run(capfd, environ=ci)

    given = (seen / "arguments").read_text().splitlines()
    assert (
        (seen / "ci").read_text(),
        [re.sub(r"\A--reports=/.+", "--reports=<dir>", one) for one in given],
    ) == (f"{fmt_sees}\n", arguments)


def test_without_an_environ_ci_is_read_from_the_process(
    capfd, project, monkeypatch
):
    seen = project.parent / "arguments"
    suite("a", body=f"printf '%s\\n' \"$@\" > '{seen}'")
    monkeypatch.setenv("CI", "true")

    main([], clock=ticking())

    assert seen.read_text().splitlines()[1:] == ["--keep-going"]


def test_git_location_variables_reach_neither_script_fmt_nor_a_suite(
    capfd, project
):
    seen = project.parent
    say = 'echo "${GIT_DIR-unset} ${GIT_INDEX_FILE-unset}"'
    fmt(f"{say} > '{seen}/fmt'")
    suite("a", body=f"{say} > '{seen}/a'")

    run(
        capfd,
        environ={"GIT_DIR": "/elsewhere", "GIT_INDEX_FILE": "/elsewhere/i"},
    )

    assert ((seen / "fmt").read_text(), (seen / "a").read_text()) == (
        "unset unset\n",
        "unset unset\n",
    )


@dataclass(frozen=True)
class Surroundings:
    cwd: str
    stdin: str
    reports_is_absolute: bool
    in_reports_at_start: str
    reports_left_after: bool


def surroundings(seen, name):
    reports = Path((seen / f"{name}.reports").read_text().rstrip("\n"))
    return Surroundings(
        cwd=(seen / f"{name}.cwd").read_text(),
        stdin=(seen / f"{name}.stdin").read_text(),
        reports_is_absolute=reports.is_absolute(),
        in_reports_at_start=(seen / f"{name}.listed").read_text(),
        reports_left_after=reports.exists(),
    )


@pytest.fixture
def an_answer_on_stdin(tmp_path):
    """Give this process an answer to read on file descriptor 0."""
    answer = tmp_path / "answer"
    answer.write_text("yes\n")
    saved = os.dup(0)
    with answer.open() as opened:
        os.dup2(opened.fileno(), 0)
    yield
    os.dup2(saved, 0)
    os.close(saved)


def test_a_suite_runs_at_the_root_with_no_input_and_an_empty_reports_folder(
    capfd, project, an_answer_on_stdin
):
    seen = project.parent
    for name in ("a", "b"):
        suite(
            name,
            body=f"echo \"$reports\" > '{seen}/{name}.reports'\n"
            f"pwd > '{seen}/{name}.cwd'\n"
            f"ls -A \"$reports\" > '{seen}/{name}.listed'\n"
            f"cat > '{seen}/{name}.stdin'",
            reports={f"{name}.xml": report(PASSED)},
        )

    run(capfd)

    expected = Surroundings(
        cwd=f"{project}\n",
        stdin="",
        reports_is_absolute=True,
        in_reports_at_start="",
        reports_left_after=False,
    )
    assert (surroundings(seen, "a"), surroundings(seen, "b")) == (
        expected,
        expected,
    )


# Runs main as a terminal would, on a clock where all that ends takes 1.2 s.
CHILD = f"""
import itertools, signal, sys
sys.path.insert(0, {str(SOURCE)!r})
from bs_checks.suites import main
signal.signal(signal.SIGINT, signal.default_int_handler)
sys.exit(main([], clock=itertools.count(0, 1_200_000_000).__next__))
"""


def python_script(name, code):
    """Write an executable at name that runs the Python code."""
    source = Path.cwd().parent / f"{Path(name).name}.py"
    source.write_text(code)
    executable(
        name,
        f"#!/usr/bin/env sh\nexec '{sys.executable}' '{source}' \"$@\"\n",
    )


# Starts a program of its own, says which two processes run, and waits.
STARTS_A_PROGRAM = """
import os, subprocess, sys, time
program = subprocess.Popen([sys.executable, "-c", "import time; time.sleep(60)"])
with open({pids!r} + ".new", "w") as said:
    said.write(f"{{os.getpid()}} {{program.pid}}")
os.replace({pids!r} + ".new", {pids!r})
time.sleep(60)
"""

# Notes each stop it gets and finishes its cleaning up when it is released.
CLEANS_UP = """
import signal, time
from pathlib import Path

def stop(number, frame):
    with open({stops!r}, "a") as noted:
        noted.write("stop\\n")

signal.signal(signal.SIGTERM, stop)
signal.signal(signal.SIGINT, stop)
Path({ready!r}).touch()
deadline = time.monotonic() + 60
while not Path({release!r}).exists() and time.monotonic() < deadline:
    time.sleep(0.01)
Path({cleaned!r}).touch()
"""


@pytest.fixture
def start_script_test():
    """Start main in a child process that is killed when the test ends."""
    started = []

    def start(preexec_fn=None):
        env = {name: value for name, value in os.environ.items()}
        env.pop("CI", None)
        child = subprocess.Popen(
            [sys.executable, "-c", CHILD],
            env=env,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            text=True,
            start_new_session=True,
            preexec_fn=preexec_fn,
        )
        started.append(child)
        return child

    yield start
    for child in started:
        if child.poll() is None:
            child.kill()
            child.wait()


def wait_for(path, child):
    deadline = time.monotonic() + 10
    while not path.exists():
        if child.poll() is not None:
            pytest.fail(f"bs-test ended first:\n{child.communicate()[1]}")
        if time.monotonic() > deadline:
            pytest.fail(f"{path.name} was never written")
        time.sleep(0.01)


def is_running(pid):
    try:
        os.kill(pid, 0)
    except ProcessLookupError:
        return False
    try:
        stat = Path(f"/proc/{pid}/stat").read_text()
    except (FileNotFoundError, ProcessLookupError):
        # It ended since the kill, unless there is no /proc to ask.
        return not Path("/proc/self").exists()
    # A zombie has ended and only waits to be reaped.
    return stat.rsplit(") ", 1)[1][0] != "Z"


def still_running(pids):
    """Return those of pids that do not end within 5 s, and kill them."""
    deadline = time.monotonic() + 5
    while any(map(is_running, pids)) and time.monotonic() < deadline:
        time.sleep(0.01)
    left = [pid for pid in pids if is_running(pid)]
    for pid in left:
        os.kill(pid, signal.SIGKILL)
    return left


def finished(child):
    stdout, stderr = child.communicate(timeout=10)
    named = LOG_LINE.match(stdout)
    if named:
        stdout = stdout.replace(named[1], "LOG")
        stderr = stderr.replace(named[1], "LOG")
    return Outcome(child.returncode, stdout, without_no_limits(stderr))


@pytest.mark.parametrize(
    "stop,stopped,lines,status",
    [
        (
            signal.SIGTERM,
            "script/test.d/go",
            ("script/fmt: ok (1.2 s)", "a: ok (1.2 s), no report"),
            143,
        ),
        (
            signal.SIGINT,
            "script/test.d/go",
            ("script/fmt: ok (1.2 s)", "a: ok (1.2 s), no report"),
            130,
        ),
        (signal.SIGTERM, "script/fmt", (), 143),
    ],
    ids=[
        "SIGTERM ends the suite and what it started and exits 143",
        "Ctrl-C ends the suite and what it started and exits 130",
        "a stop while script/fmt runs starts no suite",
    ],
)
def test_a_stopped_run_stops_what_is_running(
    stop, stopped, lines, status, project, start_script_test
):
    ran = project.parent / "ran"
    pids = project.parent / "pids"
    suite("a", body=f"echo a >> '{ran}'")
    suite("node", body=f"echo node >> '{ran}'")
    python_script(stopped, STARTS_A_PROGRAM.format(pids=str(pids)))
    child = start_script_test()
    wait_for(pids, child)
    running = [int(pid) for pid in pids.read_text().split()]

    child.send_signal(stop)

    left = still_running(running)
    got = finished(child)
    assert (got, left, "node" in ran.read_text() if ran.exists() else False) == (
        Outcome(
            status,
            screen(*lines, "script/test: stopped; full output in LOG"),
            "",
        ),
        [],
        False,
    )


def test_ctrl_c_ends_a_program_an_sh_suite_started_in_the_background(
    project, start_script_test
):
    pids = project.parent / "pids"
    # sh makes what it starts with & ignore SIGINT.
    suite(
        "go",
        body="sleep 60 &\n"
        f"echo \"$$ $!\" > '{pids}.new'\n"
        f"mv '{pids}.new' '{pids}'\n"
        "wait",
    )
    child = start_script_test()
    wait_for(pids, child)
    running = [int(pid) for pid in pids.read_text().split()]

    child.send_signal(signal.SIGINT)

    left = still_running(running)
    assert (finished(child), left) == (
        Outcome(
            130,
            screen(
                "script/fmt: ok (1.2 s)",
                "script/test: stopped; full output in LOG",
            ),
            "",
        ),
        [],
    )


# Says which process it is, and cleans up before it ends when it is stopped.
SLOW_TO_STOP = """
import os, signal, sys, time
from pathlib import Path

def stop(number, frame):
    {cleaning}
    Path({cleaned!r}).touch()
    sys.exit(0)

signal.signal(signal.SIGTERM, stop)
with open({pid!r} + ".new", "w") as said:
    said.write(str(os.getpid()))
os.replace({pid!r} + ".new", {pid!r})
{printing}
time.sleep(60)
"""


@pytest.mark.parametrize(
    "cleaning",
    [
        "time.sleep(1)",
        # More than a pipe holds, after sh has ended.
        "time.sleep(0.2); sys.stdout.write('x' * 2**20); sys.stdout.flush()",
    ],
    ids=[
        "a program that takes 1 s to clean up is waited for",
        "a program that prints 1 MiB while cleaning up gets to finish",
    ],
)
def test_a_program_slow_to_stop_has_ended_when_the_stopped_run_exits(
    cleaning, project, start_script_test
):
    pid, cleaned = project.parent / "pid", project.parent / "cleaned"
    program = project.parent / "slow_to_stop.py"
    program.write_text(
        SLOW_TO_STOP.format(
            pid=str(pid),
            cleaned=str(cleaned),
            cleaning=cleaning,
            printing="pass",
        )
    )
    # sh waits for the program and dies of SIGTERM at once, before it has.
    suite("go", body=f"'{sys.executable}' '{program}'")
    child = start_script_test()
    wait_for(pid, child)
    running = int(pid.read_text())

    child.send_signal(signal.SIGTERM)

    got = finished(child)
    at_exit = (is_running(running), cleaned.exists())
    still_running([running])
    assert (got, at_exit) == (
        Outcome(
            143,
            screen(
                "script/fmt: ok (1.2 s)",
                "script/test: stopped; full output in LOG",
            ),
            "",
        ),
        (False, True),
    )


# Forks a program that stays in the suite's process group, then leaves the group
# itself and never reaps it: a program that SIGTERM ends stays a zombie there.
LEAVES_A_ZOMBIE = """
import os, time

zombie = os.fork()
if zombie == 0:
    time.sleep(60)
    os._exit(0)
os.setsid()
with open({pids!r} + ".new", "w") as said:
    said.write(f"{{os.getpid()}} {{zombie}}")
os.replace({pids!r} + ".new", {pids!r})
time.sleep(60)
"""


@pytest.fixture
def pids_to_kill(tmp_path):
    """A file of process ids, each killed when the test ends."""
    pids = tmp_path / "pids_to_kill"
    yield pids
    for pid in pids.read_text().split() if pids.exists() else []:
        with contextlib.suppress(ProcessLookupError):
            os.kill(int(pid), signal.SIGKILL)


def state_of(pid):
    """Return the state letter ps gives the process, "Z" for a zombie."""
    shown = subprocess.run(
        ["ps", "-o", "stat=", "-p", str(pid)], capture_output=True, text=True
    )
    return shown.stdout.strip()[:1]


def test_a_stopped_run_does_not_wait_for_a_program_that_ended_unreaped(
    project, start_script_test, pids_to_kill
):
    program = project.parent / "leaves_a_zombie.py"
    program.write_text(LEAVES_A_ZOMBIE.format(pids=str(pids_to_kill)))
    # In the background, so that the program does not lead the group.
    suite("go", body=f"'{sys.executable}' '{program}' &\nwait")
    child = start_script_test()
    wait_for(pids_to_kill, child)
    zombie = int(pids_to_kill.read_text().split()[1])

    child.send_signal(signal.SIGTERM)

    got = finished(child)
    assert (got, state_of(zombie)) == (
        Outcome(
            143,
            screen(
                "script/fmt: ok (1.2 s)",
                "script/test: stopped; full output in LOG",
            ),
            "",
        ),
        "Z",
    )


def cap_files_at_512_mib():
    resource.setrlimit(resource.RLIMIT_FSIZE, (512 * 1024**2,) * 2)


@pytest.mark.parametrize(
    "program",
    ["sleep 30", "cat /dev/zero"],
    ids=[
        "a silent one is not waited for",
        "one that never stops printing is not waited for",
    ],
)
def test_a_background_program_holding_a_suites_output_is_not_waited_for(
    program, project, start_script_test, pids_to_kill
):
    # In a child process, so that a run that waits fails after 10 s, with its
    # log capped so that it cannot fill the disk until then. The sleep gives
    # the program time to start before the suite ends. That copy_for stops at
    # its time limit and that the last drain is bounded are both proven in
    # test_bs_test_pipes.py.
    suite("go", body=f"{program} &\necho $! > '{pids_to_kill}'\nsleep 0.02")

    child = start_script_test(preexec_fn=cap_files_at_512_mib)
    try:
        got = finished(child)
    finally:
        # A log of zeros is large, and pytest keeps its folders.
        shutil.rmtree("tmp", ignore_errors=True)

    assert got == Outcome(
        0,
        screen(
            "script/fmt: ok (1.2 s)",
            "go: ok (1.2 s), no report",
            "script/test: all passed; full output in LOG",
        ),
        "",
    )


@pytest.mark.parametrize(
    "stop,status",
    [(signal.SIGTERM, 143), (signal.SIGINT, 130)],
    ids=[
        "SIGTERM is passed on once and the suite is waited for",
        "Ctrl-C is passed on once and the suite is waited for",
    ],
)
def test_a_stop_is_passed_on_once_and_waited_for(
    stop, status, project, start_script_test
):
    stops, ready, release, cleaned = (
        project.parent / name
        for name in ("stops", "ready", "release", "cleaned")
    )
    python_script(
        "script/test.d/go",
        CLEANS_UP.format(
            stops=str(stops),
            ready=str(ready),
            release=str(release),
            cleaned=str(cleaned),
        ),
    )
    child = start_script_test()
    wait_for(ready, child)

    child.send_signal(stop)
    wait_for(stops, child)
    # The runner looks for a stop every 50 ms: hold the suite for several of
    # those looks, so that a stop sent again would be noted.
    time.sleep(0.5)
    release.touch()
    got = finished(child)

    assert (got, stops.read_text(), cleaned.exists()) == (
        Outcome(
            status,
            screen(
                "script/fmt: ok (1.2 s)",
                "script/test: stopped; full output in LOG",
            ),
            "",
        ),
        "stop\n",
        True,
    )


def cap_files_at_1_mib():
    resource.setrlimit(resource.RLIMIT_FSIZE, (1024**2,) * 2)


LOG_IS_FULL = 'Error: The log "LOG" cannot be written: File too large.\n'
PRINTS_PAST_THE_CAP = "sys.stdout.write('x' * 2**21); sys.stdout.flush()"


def slow_to_stop_past_the_cap(project, pid, printing):
    """Write a suite whose program is slow to stop when the log is capped.

    Stopped, it prints more than the cap and than a pipe holds, waits for a
    second SIGTERM, and says in the files cleaned and again that it got to the
    end and that the second one came. sh, which started it, dies at once.
    """
    cleaned, again = project.parent / "cleaned", project.parent / "again"
    cleaning = (
        "signal.signal(signal.SIGTERM, "
        f"lambda *_: Path({str(again)!r}).touch()); "
        f"{PRINTS_PAST_THE_CAP}; time.sleep(0.5)"
    )
    program = project.parent / "slow_to_stop.py"
    program.write_text(
        SLOW_TO_STOP.format(
            pid=str(pid),
            cleaned=str(cleaned),
            cleaning=cleaning,
            printing=printing,
        )
    )
    suite("go", body=f"'{sys.executable}' '{program}'")
    return cleaned, again


def test_a_full_log_ends_the_run_once_the_suite_has_been_stopped(
    project, start_script_test, pids_to_kill
):
    cleaned, again = slow_to_stop_past_the_cap(
        project, pids_to_kill, printing="os.write(1, b'x' * 2**21)"
    )
    child = start_script_test(preexec_fn=cap_files_at_1_mib)

    got = finished(child)

    running = int(pids_to_kill.read_text())
    assert (got, is_running(running), cleaned.exists(), again.exists()) == (
        Outcome(2, screen("script/fmt: ok (1.2 s)"), LOG_IS_FULL),
        False,
        True,
        False,
    )


def test_a_log_that_fills_while_a_stopped_suite_cleans_up_keeps_the_stop(
    project, start_script_test, pids_to_kill
):
    cleaned, again = slow_to_stop_past_the_cap(
        project, pids_to_kill, printing="pass"
    )
    child = start_script_test(preexec_fn=cap_files_at_1_mib)
    wait_for(pids_to_kill, child)
    running = int(pids_to_kill.read_text())

    child.send_signal(signal.SIGTERM)

    got = finished(child)
    assert (got, is_running(running), cleaned.exists(), again.exists()) == (
        Outcome(
            143,
            screen(
                "script/fmt: ok (1.2 s)",
                "script/test: stopped; full output in LOG",
            ),
            LOG_IS_FULL,
        ),
        False,
        True,
        False,
    )


def test_a_log_that_fills_as_a_failed_tests_error_is_logged_ends_the_run(
    project, start_script_test
):
    # The output fits under the cap; the error logged after it does not.
    failed = f'<failure message="boom">{"x" * 1000}</failure>'
    suite(
        "go",
        body=f"head -c {1024**2 - 100} /dev/zero",
        reports={"go.xml": report(failed)},
        ends="exit 1",
    )
    child = start_script_test(preexec_fn=cap_files_at_1_mib)

    got = finished(child)

    assert got == Outcome(2, screen("script/fmt: ok (1.2 s)"), LOG_IS_FULL)
