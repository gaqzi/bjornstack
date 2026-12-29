"""The bs-test command: its arguments and the order of a run."""

import os
import sys
import tempfile
import time
from functools import partial
from pathlib import Path

from bs_checks.suites import screen
from bs_checks.suites.limits import limits_for, parse_limits, shown_load
from bs_checks.suites.places import files_by_name, find_place
from bs_checks.suites.processes import LogError, Runner, stop_signals
from bs_checks.suites.project import (
    FMT,
    LIMITS,
    LOGS,
    SUITES,
    GitError,
    chosen_suites,
    find_suites,
    limits_content,
    make_log,
    project_files,
    report_files,
    without_git_location,
)
from bs_checks.suites.results import verdict


def main(
    argv=None,
    version="unknown",
    environ=None,
    clock=time.monotonic_ns,
    load=None,
    cores=None,
) -> int:
    """Run script/fmt and the suites of the working directory's project.

    argv is the arguments after the command's name, sys.argv's when None, and
    environ the environment script/fmt and the suites get, os.environ when
    None, less git's location variables. clock returns nanoseconds and times
    each run. load returns the 1-minute load, raising OSError when it cannot be
    read, and is os.getloadavg's when None; cores is the machine's core count,
    os.cpu_count() when None. A lone `--version` prints the version.

    Each executable file directly in script/test.d/ whose name does not start
    with a dot is a suite, run in name order after script/fmt. Every other
    argument names a suite: only the named ones run, each once, or all of them
    when none is named. All they print goes to a new log in tmp/test/, with
    the whole error of each failed test under its suite's. A line for each is
    printed when it ends, and under a suite's each failed test with its place
    and its error, cut when long. The last lines of the output are printed
    when script/fmt fails, and when a suite that was started fails with a
    report that cannot be read or with no failed test in its reports. When
    git cannot list the project's files, which places are found among, an
    `Error:` line says so and no place is shown. A suite is given
    `--reports=<dir>`, and `--keep-going` when CI is set to anything but the
    empty string.

    .bjornstack/test-limits.toml holds a table for each suite with limits, in
    seconds, warn and fail, compared with the time as shown. A suite over warn
    gets an over-budget line, naming the three slowest tests of its reports and
    the load read as it started. One over fail also fails, unless it passed and
    that load, to 0.1, is at least cores. A suite without both limits gets 30 s
    and 45 s. Before anything is printed on stdout, an `Error:` line says so for
    each such suite, named or not, and then one for each entry that names no
    suite. Neither fails the run. A run refused for its arguments, script/fmt,
    script/test.d/ or the limits file says neither.

    Returns the exit status: 0 when everything passed, 1 when script/fmt or a
    suite failed, 130 or 143 when Ctrl-C or SIGTERM stopped the run, either
    of which sends what is running SIGTERM, and 2 when it could not start,
    with a line on stderr for each mistake and nothing run: a name that is no
    suite, no script/fmt or suite, a suite that is not executable, a limits
    file that is broken or cannot be read, a git failure or a log that cannot
    be made. It is also 2 when the log cannot be written: what is running is
    stopped and an `Error:` line says so. A stopped run keeps its status then.
    """
    args = sys.argv[1:] if argv is None else argv
    if args == ["--version"]:
        print(f"bs-test {version}")
        return 0
    root = Path.cwd()
    names, mistakes = find_suites(root)
    chosen, unknown = chosen_suites(args, names)
    if names:
        # With no suite there is none to list, and find_suites says so.
        unknown_lines = [screen.unknown_suite(name, names) for name in unknown]
        mistakes = [*unknown_lines, *mistakes]
    entries, limit_mistakes = _read_limits(root)
    mistakes += limit_mistakes
    if mistakes:
        return _refuse(*mistakes)
    limits, wrong_limits = limits_for(names, entries)
    for wrong in wrong_limits:
        _complain(f'File "{LIMITS}" {wrong}')
    try:
        env = without_git_location(os.environ if environ is None else environ)
    except GitError as err:
        return _refuse(str(err))
    try:
        log = make_log()
    except OSError as err:
        return _refuse(f'A log in "{LOGS}" cannot be made: {err}')
    _say(screen.first_line(log))
    with open(log, "a+b", buffering=0) as output, stop_signals() as stop:
        runner = Runner(root, env, output, stop, clock)
        show = partial(_show_failed, runner, root, env, log)
        run_suite = partial(
            _run_suite,
            runner,
            ci=bool(env.get("CI")),
            show=show,
            limits=limits,
            read_load=load or (lambda: os.getloadavg()[0]),
            cores=os.cpu_count() if cores is None else cores,
            log=log,
        )
        try:
            failed = _run_all(chosen, partial(_run_fmt, runner, log), run_suite)
        except LogError as err:
            _complain(f'The log "{log}" cannot be written: {err}.')
            if stop.number is None:
                return 2
        if stop.number is not None:
            _say(screen.stopped_line(log))
            return 128 + stop.number
    _say(screen.last_line(failed, chosen if args else (), log))
    return 1 if failed else 0


def _read_limits(root):
    """Return the entries of root's limits file and the file's mistakes."""
    try:
        content = limits_content(root)
    except OSError as err:
        return {}, [f'File "{LIMITS}" cannot be read: {err.strerror}.']
    entries, mistakes = parse_limits(content)
    return entries, [f'File "{LIMITS}" {mistake}' for mistake in mistakes]


def _refuse(*mistakes):
    for mistake in mistakes:
        _complain(mistake)
    return 2


def _complain(mistake):
    print(f"Error: {screen.printable(mistake)}", file=sys.stderr, flush=True)


def _say(*lines):
    for line in lines:
        print(line, flush=True)


def _run_all(names, run_fmt, run_suite):
    """Run script/fmt and the named suites until done or stopped.

    Returns the names of those that failed, in the order they ran.
    """
    failed = []
    for name in (FMT, *names):
        passed = run_fmt() if name == FMT else run_suite(name)
        if passed is None:
            break
        if not passed:
            failed.append(name)
    return failed


def _run_fmt(runner, log):
    """Run script/fmt, print its line and say whether it passed.

    Returns None when it was stopped.
    """
    ran = runner.run(FMT, FMT)
    if ran is None:
        return None
    passed = ran.returncode == 0
    line = screen.check_line(FMT, passed, ran.milliseconds)
    output = None if passed else ran.output
    _say(*screen.ended_lines(line, [], output, log))
    return passed


def _run_suite(runner, name, *, ci, show, limits, read_load, cores, log):
    """Run the suite, print what it came to and say whether it passed.

    show takes the failed tests and returns the lines that show them. limits
    holds the Limits of each suite. Returns None when it was stopped.
    """
    load = shown_load(_load_now(read_load))
    # A process the suite left may still hold the folder, which must not end
    # the run.
    with tempfile.TemporaryDirectory(
        prefix="bs-test-", ignore_cleanup_errors=True
    ) as folder:
        flags = [f"--reports={folder}"]
        if ci:
            flags.append("--keep-going")
        ran = runner.run(f"{SUITES}/{name}", name, flags)
        if ran is None:
            return None
        files = report_files(folder)
    judged = verdict(ran, files, limits[name], load, cores)
    result = judged.result
    line = screen.check_line(
        name, judged.passed, ran.milliseconds, result.notes
    )
    over_line = judged.overrun and screen.over_budget_line(
        name, ran.milliseconds, judged.overrun, judged.slowest
    )
    output = ran.output if result.unexplained else None
    failed_tests = show(result.failed)
    _say(*screen.ended_lines(line, failed_tests, output, log, over_line))
    return judged.passed


def _load_now(read_load):
    """Return what read_load returns, or None when the load cannot be read."""
    try:
        return read_load()
    except OSError:
        # The over-budget line says that the load could not be read.
        return None


def _show_failed(runner, root, env, log, failed):
    """Log the errors of failed and return the lines that show them."""
    if not failed:
        return []
    try:
        files = project_files(root, env)
    except GitError as err:
        _complain(str(err))
        files = ()
    named = files_by_name(files)
    places = [find_place(case, root, named) for case in failed]
    runner.record(screen.logged_failures(failed))
    return screen.failed_test_lines(failed, places, log)
