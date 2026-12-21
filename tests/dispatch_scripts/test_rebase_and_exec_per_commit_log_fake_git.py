"""rebase-and-exec-per-commit's --worktree and --log options, below the black-box layer.

Two halves. The pure functions parse_args and summary_line are called on the
script loaded by path, with no git. The in-process cases run the script's
`main` against the fake git as test_rebase_and_exec_per_commit_fake_git.py
does, from a caller directory that is not the repo, and read stdout, stderr and
the log file. The black-box file proves one passing and one refusing run with
the options; every other exit code's summary line, the order of the refusal
reasons and the places a path is resolved are here.
"""

import os
import signal
import sys
from dataclasses import dataclass
from pathlib import Path

import pytest

from dispatch_scripts.repos import (
    FAIL_WHERE_B_EXISTS,
    compatible_base_with_stopping_hook,
    detached_at_probe_b,
    dirty_tracked_file,
    linked_worktree,
    probe_repo,
)
from dispatch_scripts.script_shim import REBASE_SCRIPT, load_script

SCRIPT = load_script(REBASE_SCRIPT)
USAGE = (
    "usage: rebase-and-exec-per-commit [--worktree <path>] [--log <file>] "
    "[--tested <head>] <onto> <command>"
)


@pytest.mark.parametrize(
    "argv,expected",
    [
        (["main", "true"], (None, None, None, "main", "true")),
        (["--worktree", "w", "main", "true"], ("w", None, None, "main", "true")),
        (["--log", "l", "main", "true"], (None, "l", None, "main", "true")),
        (["--worktree", "w", "--log", "l", "main", "true"], ("w", "l", None, "main", "true")),
        (["--log", "l", "--worktree", "w", "main", "true"], ("w", "l", None, "main", "true")),
    ],
    ids=[
        "no options",
        "worktree",
        "log",
        "worktree then log",
        "log then worktree",
    ],
)
def test_parse_args_returns_worktree_log_onto_and_command(argv, expected):
    assert SCRIPT.parse_args(argv) == expected


@pytest.mark.parametrize(
    "argv",
    [
        [],
        ["main"],
        ["main", "true", "extra"],
        ["--bogus", "x", "main", "true"],
        ["--worktree"],
        ["main", "true", "--log"],
        ["--log"],
        ["--log", "a", "--log", "b", "main", "true"],
        ["--worktree", "a", "--worktree", "b", "main", "true"],
        ["main", "true", "--log", "l"],
    ],
    ids=[
        "no arguments",
        "no command",
        "a third positional",
        "unknown option",
        "worktree without a value",
        "log after the positionals, without a value",
        "log without a value",
        "log repeated",
        "worktree repeated",
        "log after the positionals",
    ],
)
def test_parse_args_refuses_with_the_usage_line(argv):
    with pytest.raises(SCRIPT.Refusal) as refused:
        SCRIPT.parse_args(argv)

    assert str(refused.value) == USAGE


@pytest.mark.parametrize(
    "code,values,expected",
    [
        (
            0,
            {"count": 2},
            "passed 2 commits of S onto main; log /l/out.log",
        ),
        (
            1,
            {"subject": "probe b", "commit": "c0ffee"},
            "failed on 'probe b' (c0ffee); S kept at abc123; log /l/out.log",
        ),
        (
            3,
            {"subject": "probe a"},
            "stopped on 'probe a' (conflict or other failure); "
            "S kept at abc123; log /l/out.log",
        ),
        (
            3,
            {"subject": ""},
            "stopped (conflict or other failure); S kept at abc123; log /l/out.log",
        ),
        (
            4,
            {"passed": 1, "count": 2},
            "ran on 1 of 2 commits; S kept at abc123; log /l/out.log",
        ),
        (
            130,
            {},
            "interrupted by signal 2; S kept at abc123; log /l/out.log",
        ),
        (
            143,
            {},
            "interrupted by signal 15; S kept at abc123; log /l/out.log",
        ),
    ],
    ids=[
        "passed",
        "failed on a commit",
        "stopped on a commit",
        "stopped with no commit being applied",
        "ran on some of the commits",
        "SIGINT",
        "SIGTERM",
    ],
)
def test_summary_line_for_each_exit_code(code, values, expected):
    got = SCRIPT.summary_line(
        code, branch="S", head="abc123", onto="main", log="/l/out.log", **values
    )

    assert got == expected


@dataclass(frozen=True)
class Run:
    exit_code: int
    stdout: str
    stderr: str
    log_found: object


@pytest.fixture
def git(fake_git_driver):
    return fake_git_driver


@pytest.fixture
def run_from(rebase_script_main, capfd, monkeypatch):
    """Run main from a caller directory; log_found names the needles in the log, None when no file."""

    def run(caller, args, log=None, needles=()):
        monkeypatch.chdir(caller)
        exit_code = rebase_script_main(args)
        captured = capfd.readouterr()
        return Run(
            exit_code,
            captured.out,
            captured.err,
            None
            if log is None or not log.exists()
            else tuple(n for n in needles if n in log.read_text()),
        )

    return run


@pytest.mark.skipif(os.geteuid() == 0, reason="chmod does not restrict root")
def test_git_not_running_the_command_on_every_commit_exits_4_and_logs_its_stderr(
    git, base, run_from
):
    root = linked_worktree(git, base)
    head = git.must(root, "rev-parse", "HEAD")
    log = base / "out.log"
    admin_dir = Path(git.must(root, "rev-parse", "--absolute-git-dir"))
    admin_dir.chmod(0o555)

    try:
        got = run_from(
            base,
            ["--worktree", str(root), "--log", str(log), "main", "true"],
            log,
            ("could not create temporary",),
        )
    finally:
        admin_dir.chmod(0o755)

    assert got == Run(
        4,
        f"ran on 0 of 2 commits; S kept at {head}; log {log}\n",
        "",
        ("could not create temporary",),
    )


def test_stop_that_is_not_the_command_failing_exits_3_and_the_summary_says_stopped(
    git, base, run_from
):
    root = probe_repo(git, base)
    compatible_base_with_stopping_hook(git, root)
    head = git.must(root, "rev-parse", "HEAD")
    log = base / "out.log"

    got = run_from(
        base, ["--worktree", str(root), "--log", str(log), "B2", "true"], log
    )

    assert got == Run(
        3,
        f"stopped on 'probe b' (conflict or other failure); S kept at {head}; log {log}\n",
        "",
        (),
    )


@pytest.mark.parametrize(
    "sig", [signal.SIGTERM, signal.SIGINT], ids=["SIGTERM", "SIGINT"]
)
def test_signal_during_a_logged_run_prints_the_interrupted_summary_and_exits_128_plus_it(
    git, base, rebase_script_main, capfd, monkeypatch, sig
):
    root = probe_repo(git, base)
    head = git.must(root, "rev-parse", "HEAD")
    log = base / "out.log"
    command = (
        f"if test -e b.txt; then n=0; "
        f"while ! grep -q 'passed probe a' {log} && test $n -lt 1000; "
        f"do sleep 0.01; n=$((n+1)); done; "
        f"kill -{sig.name[3:]} {os.getpid()}; exec sleep 30; fi"
    )
    monkeypatch.chdir(base)

    with pytest.raises(SystemExit) as stopped:
        rebase_script_main(["--worktree", str(root), "--log", str(log), "main", command])

    assert (stopped.value.code, capfd.readouterr().out) == (
        128 + sig,
        f"interrupted by signal {int(sig)}; S kept at {head}; log {log}\n",
    )


def test_worktree_without_log_acts_on_that_tree_and_prints_no_summary(
    git, base, run_from
):
    root = probe_repo(git, base)

    got = run_from(base, ["--worktree", str(root), "main", "true"])

    assert (got.exit_code, got.stdout, got.log_found) == (
        0,
        "passed probe a\npassed probe b\n",
        None,
    )


def test_log_without_worktree_runs_in_the_current_directory_and_writes_log_and_summary(
    git, base, run_from
):
    root = probe_repo(git, base)
    log = base / "out.log"

    got = run_from(
        root,
        ["--log", str(log), "main", "true"],
        log,
        ("passed probe a", "passed probe b"),
    )

    assert got == Run(
        0,
        f"passed 2 commits of S onto main; log {log}\n",
        "",
        ("passed probe a", "passed probe b"),
    )


def test_relative_log_resolves_against_the_callers_directory_not_the_worktree(
    git, base, run_from
):
    root = probe_repo(git, base)
    (base / "logs").mkdir()

    got = run_from(
        base, ["--worktree", str(root), "--log", "logs/out.log", "main", "true"]
    )

    assert (got, (base / "logs" / "out.log").exists(), (root / "logs").exists()) == (
        Run(0, "passed 2 commits of S onto main; log logs/out.log\n", "", None),
        True,
        False,
    )


def test_every_reason_to_refuse_is_named_once_per_line_in_the_acceptance_order(
    git, base, run_from
):
    root = probe_repo(git, base)
    detached_at_probe_b(git, root)
    dirty_tracked_file(git, root)
    log = base / "out.log"

    got = run_from(base, ["--worktree", str(root), "--log", str(log), "nosuch", " "], log)

    assert got == Run(
        2,
        "",
        "empty command\n"
        "not on a branch (HEAD is detached)\n"
        "working tree has changes; commit or stash them first\n"
        "unknown base nosuch\n",
        None,
    )


def test_input_reasons_come_in_order_and_skip_the_repo_state_checks_when_the_worktree_is_not_one(
    git, base, run_from
):
    probe_repo(git, base)
    plain = base / "plain"
    plain.mkdir()
    log = base / "nodir" / "out.log"

    got = run_from(base, ["--worktree", str(plain), "--log", str(log), "main", ""], log)

    assert got == Run(
        2,
        "",
        "empty command\n"
        f"not a git work tree: {plain}\n"
        f"log directory missing: {base / 'nodir'}\n",
        None,
    )


@pytest.mark.parametrize(
    "where",
    ["a directory that is not a work tree", "a path that does not exist"],
)
def test_worktree_that_is_not_a_work_tree_is_refused_with_its_path(
    git, base, run_from, where
):
    probe_repo(git, base)
    path = base / "plain"
    if where == "a directory that is not a work tree":
        path.mkdir()

    got = run_from(base, ["--worktree", str(path), "main", "true"])

    assert got == Run(2, "", f"not a git work tree: {path}\n", None)


def test_log_in_a_missing_directory_is_refused_naming_the_directory(
    git, base, run_from
):
    root = probe_repo(git, base)

    got = run_from(root, ["--log", "nodir/out.log", "main", "true"])

    assert got == Run(2, "", "log directory missing: nodir\n", None)
