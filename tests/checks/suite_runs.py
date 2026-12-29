"""Running bs-test's main in the current repository, with suites of sh."""

import itertools
import os
import re
from dataclasses import dataclass
from pathlib import Path

from bs_checks.suites import main
from checks.repos import write

LOG_LINE = re.compile(
    r"\Ascript/test: full output in (tmp/test/\d{8}T\d{6}Z\.[^./\s]+\.log)\n"
)

# What bs-test says on every run of a suite that has no limits of its own.
# Most tests are about something else and give their suites none.
NO_LIMITS = re.compile(
    r'^Error: File "\.bjornstack/test-limits\.toml" does not set both warn and'
    r' fail for "[^"\n]*", so 30 s and 45 s are used\. Set both\.\n',
    re.MULTILINE,
)

PASSED = ""
FAILED = '<failure message="boom">boom</failure>'
ERRORED = '<error message="boom">boom</error>'
SKIPPED = '<skipped message="later"/>'
FLAKY = '<flakyFailure message="once">once</flakyFailure>'


def report(*results):
    """A JUnit XML report with one test for each result."""
    cases = "".join(
        f'<testcase classname="shop" name="test_{number}">{result}</testcase>\n'
        for number, result in enumerate(results)
    )
    return f"<testsuites><testsuite>\n{cases}</testsuite></testsuites>\n"


def executable(name, text):
    write(name, text)
    Path(name).chmod(0o755)


def fmt(body="exit 0"):
    executable("script/fmt", f"#!/usr/bin/env sh\n{body}\n")


def suite(name, body="", reports=None, ends="exit 0"):
    """Write script/test.d/<name>.

    It runs body, writes each of reports, {file name: text}, to the folder it
    is given, and then runs ends. body can use that folder as $reports.
    """
    written = "".join(
        f"cat > \"$reports/{file}\" <<'END'\n{text}END\n"
        for file, text in (reports or {}).items()
    )
    executable(
        f"script/test.d/{name}",
        "#!/usr/bin/env sh\n"
        "for flag; do\n"
        "  case $flag in --reports=*) reports=${flag#--reports=} ;; esac\n"
        "done\n"
        f"{body}\n{written}{ends}\n",
    )


def clock_of(*milliseconds):
    """A clock on which each timed run takes the next of milliseconds."""
    readings = []
    started = 5_000_000_000
    for took in milliseconds:
        readings += [started, started + took * 1_000_000]
        started += took * 1_000_000 + 1_000_000_000
    return iter(readings).__next__


def ticking():
    """A clock on which everything timed takes 1.2 s."""
    return itertools.count(0, 1_200_000_000).__next__


@dataclass(frozen=True)
class Outcome:
    status: int
    stdout: str
    stderr: str


def without_no_limits(stderr):
    return NO_LIMITS.sub("", stderr)


def run(
    capfd, argv=(), environ=None, clock=None, all_errors=False, **machine
):
    """Run main and return its Outcome, with LOG for the log's path.

    Also returns the log's path, None when the first line names none. machine
    holds main's load and cores, for a test that is about them. The lines for
    suites without limits are left out of stderr unless all_errors.
    """
    status = main(
        list(argv),
        environ={"PATH": os.environ["PATH"]} | (environ or {}),
        clock=clock or ticking(),
        **machine,
    )
    printed = capfd.readouterr()
    stdout, log = printed.out, None
    named = LOG_LINE.match(stdout)
    if named:
        log = Path(named[1])
        stdout = stdout.replace(named[1], "LOG")
    stderr = printed.err if all_errors else without_no_limits(printed.err)
    return Outcome(status, stdout, stderr), log


def under_last_lines(*shown):
    """The lines under one that announces the last lines shown."""
    return (
        "",
        *(f"    {line}" for line in shown),
        "",
        "  full output in LOG",
        "",
    )


def screen(*lines):
    """The whole stdout of a run that made a log."""
    return "".join(
        f"{line}\n" for line in ("script/test: full output in LOG", *lines)
    )
