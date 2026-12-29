"""The last output bs-test shows of what broke without a failed test.

Driven through bs_checks.suites.main, with suites and script/fmt of sh.
"""

import pytest

from checks.suite_runs import (
    FAILED,
    Outcome,
    executable,
    fmt,
    report,
    run,
    screen,
    suite,
    under_last_lines,
)

pytestmark = pytest.mark.slow


def numbered(first, last):
    return [f"l{number}" for number in range(first, last + 1)]


def text(lines):
    return "".join(f"{line}\n" for line in lines).encode()


def unpadded(lines):
    """lines without trailing space: a blank line may keep its indent."""
    return [line.rstrip() for line in lines]


@pytest.mark.parametrize(
    "printed,shown",
    [
        (b"", ["(it printed nothing)"]),
        (b"\n\n\n", ["(it printed nothing)"]),
        (text(numbered(1, 20)), numbered(1, 20)),
        (text(numbered(1, 21)), numbered(2, 21)),
        (text([*numbered(1, 21), "", "", ""]), numbered(2, 21)),
        (
            text([*numbered(1, 10), "", *numbered(11, 20)]),
            [*numbered(2, 10), "", *numbered(11, 20)],
        ),
        (text(["x" * 200]), ["x" * 200]),
        (text(["x" * 201]), ["x" * 200 + "..."]),
        (b"\x1b[31mred\x1b[0m and \x1b[1;32mgreen\x1b[m\n", ["red and green"]),
        (
            "a\tb\rc\x7fd\u200be\n".encode(),
            ["a\tb\\rc\\x7fd\\u200be"],
        ),
        (b"a\xffb\n", ["a\\udcffb"]),
    ],
    ids=[
        "a suite that printed nothing is said to have",
        "only blank lines count as nothing printed",
        "20 lines are all shown",
        "of 21 lines the last 20 are shown",
        "blank lines at the end are not counted",
        "a blank line between others is shown and counted",
        "a line of 200 characters is whole",
        "a line of 201 characters is cut after 200",
        "terminal colour codes are dropped",
        "what is not printable is escaped and a tab is kept",
        "a byte that is not UTF-8 is shown escaped",
    ],
)
def test_the_last_lines_of_a_suite_that_broke(printed, shown, capfd, project):
    output = project.parent / "output"
    output.write_bytes(printed)
    fmt("echo formatting")
    suite("go", body=f"cat '{output}'", ends="exit 1")

    got, _ = run(capfd)

    assert unpadded(got.stdout.split("\n")) == unpadded(
        screen(
            "script/fmt: ok (1.2 s)",
            "go: FAILED (1.2 s), no report; last lines:",
            *under_last_lines(*shown),
            "script/test: failed: go; full output in LOG",
        ).split("\n")
    )


def test_stdout_and_stderr_are_shown_in_the_order_they_were_printed(
    capfd, project
):
    suite(
        "go",
        body="echo one\necho two >&2\necho three\necho four >&2",
        ends="exit 1",
    )

    got, _ = run(capfd)

    assert got == Outcome(
        1,
        screen(
            "script/fmt: ok (1.2 s)",
            "go: FAILED (1.2 s), no report; last lines:",
            *under_last_lines("one", "two", "three", "four"),
            "script/test: failed: go; full output in LOG",
        ),
        "",
    )


def test_the_last_lines_follow_the_failed_tests_when_a_report_is_unreadable(
    capfd, project
):
    suite(
        "go",
        body="echo vetting",
        reports={"a.xml": report(FAILED), "b.xml": ""},
        ends="exit 1",
    )

    got, _ = run(capfd)

    assert got == Outcome(
        1,
        screen(
            "script/fmt: ok (1.2 s)",
            "go: FAILED (1.2 s), 1 of 1 tests failed,"
            " its report b.xml cannot be read",
            "",
            "  shop test_0",
            "    boom",
            "",
            "  last lines:",
            *under_last_lines("vetting"),
            "script/test: failed: go; full output in LOG",
        ),
        "",
    )


def test_a_failing_script_fmt_shows_its_last_lines(capfd, project):
    fmt("echo 'Error: File \"a.go\" has 2,100 lines.'\nexit 1")
    suite("go")

    got, _ = run(capfd)

    assert got == Outcome(
        1,
        screen(
            "script/fmt: FAILED (1.2 s); last lines:",
            *under_last_lines('Error: File "a.go" has 2,100 lines.'),
            "go: ok (1.2 s), no report",
            "script/test: failed: script/fmt; full output in LOG",
        ),
        "",
    )


def test_a_script_fmt_that_cannot_be_started_fails_and_shows_why(
    capfd, project
):
    executable("script/fmt", "#!/nonexistent/sh\n")
    suite("go")

    got, _ = run(capfd)

    lines = got.stdout.splitlines()
    # The line shown ends in a path, so only the facts in it are checked.
    shown = [line for line in lines if line.startswith("    ")]
    assert (
        got.status,
        [line for line in lines if line not in shown],
        [
            ("cannot be started" in line, "No such file or directory" in line)
            for line in shown
        ],
        got.stderr,
    ) == (
        1,
        screen(
            "script/fmt: FAILED (1.2 s); last lines:",
            *under_last_lines(),
            "go: ok (1.2 s), no report",
            "script/test: failed: script/fmt; full output in LOG",
        ).splitlines(),
        [(True, True)],
        "",
    )
