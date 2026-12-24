"""rebase-and-exec-per-commit, in-process: the real script's `main` against a fake git.

Each case builds a repo through the fake (base commit on "main", branch "S"
with "probe a" and "probe b" on top), loads the script by path, and runs its
`main(argv)` in the repo's directory with its `subprocess` replaced by a shim
that answers every `git` call from the fake (see script_shim.py). It compares
one Outcome. Real git is not run here: the fake's answers are checked against
real git by the contract suite in contract/, and the whole file runs in well
under a second. The file is small because there is no lower layer: the script
is glue over `git rebase --exec` and `git rebase --abort`, so its behaviour is
only visible through git's answers. Every scenario of the story and every row
of its refusal outline is one test.

Two things differ from running the script as a process. The signal cases
deliver the real signal to this test process from the exec command, and `main`
leaves by raising SystemExit(128 + n), which is what the script's handler
does; the handlers are put back after every case. No exec command asks git
anything in a shell expression, because the fake answers only `git ` lines.
"""

import os
import signal
import sys
from dataclasses import dataclass, replace
from pathlib import Path

import pytest

from dispatch_scripts.repos import (
    FAIL_WHERE_B_EXISTS,
    compatible_base_with_stopping_hook,
    conflicting_base,
    detached_at_probe_b,
    dirty_tracked_file,
    linked_worktree,
    moved_base,
    probe_repo,
    rebase_started,
    reset_to_base,
    unchanged,
    unrelated_history,
    untracked_file,
)

SUBJECTS = ("probe a", "probe b")
# Words split by empty quotes so the command's own text, which the script and
# git both echo, does not contain what the tests look for.
DIAGNOSTIC_COMMAND = (
    'echo DIAG-ON-""STDERR >&2; echo DIAG-ON-""STDOUT; ' + FAIL_WHERE_B_EXISTS
)
GIT_LOCATION_VARIABLES = (
    "GIT_ALTERNATE_OBJECT_DIRECTORIES",
    "GIT_OBJECT_DIRECTORY",
    "GIT_DIR",
    "GIT_WORK_TREE",
    "GIT_IMPLICIT_WORK_TREE",
    "GIT_GRAFT_FILE",
    "GIT_INDEX_FILE",
    "GIT_NO_REPLACE_OBJECTS",
    "GIT_REPLACE_REF_BASE",
    "GIT_PREFIX",
    "GIT_SHALLOW_FILE",
    "GIT_COMMON_DIR",
)


@dataclass(frozen=True)
class Outcome:
    exit_code: int
    branch: str
    head_unchanged: bool
    subjects: tuple
    rebase_in_progress: bool
    tracked_status: str
    passed: tuple
    stderr_found: tuple
    stdout_found: tuple
    stderr_lines_found: tuple


def outcome(**overrides):
    clean = Outcome(
        exit_code=0,
        branch="S",
        head_unchanged=True,
        subjects=("base", "base lib", "probe a", "probe b"),
        rebase_in_progress=False,
        tracked_status="",
        passed=("probe a", "probe b"),
        stderr_found=(),
        stdout_found=(),
        stderr_lines_found=(),
    )
    return replace(clean, **overrides)


@pytest.fixture
def git(fake_git_driver):
    return fake_git_driver


def observe(
    git, root, before, exit_code, captured, needles, stdout_needles=(), stderr_lines=()
):
    state_dir = root / git.must(root, "rev-parse", "--git-path", "rebase-merge")
    stdout_lines = captured.out.split("\n")
    return Outcome(
        exit_code=exit_code,
        branch=git.must(root, "rev-parse", "--abbrev-ref", "HEAD"),
        head_unchanged=git.must(root, "rev-parse", "HEAD") == before,
        subjects=tuple(git.must(root, "log", "--format=%s", "--reverse").split("\n")),
        rebase_in_progress=state_dir.exists(),
        tracked_status=git.run(
            root, "status", "--porcelain", "--untracked-files=no"
        ).stdout.rstrip("\n"),
        passed=tuple(
            s
            for s in SUBJECTS
            if any("passed" in line and s in line for line in stdout_lines)
        ),
        stderr_found=tuple(n for n in needles if n in captured.err),
        stdout_found=tuple(n for n in stdout_needles if n in captured.out),
        stderr_lines_found=tuple(
            n for n in stderr_lines if n in captured.err.split("\n")
        ),
    )


@pytest.fixture
def run_script(git, rebase_script_main, capfd, monkeypatch):
    def run(root, args, needles, stdout_needles=(), stderr_lines=()):
        before = git.must(root, "rev-parse", "HEAD")
        monkeypatch.chdir(root)
        exit_code = rebase_script_main(args)
        return observe(
            git,
            root,
            before,
            exit_code,
            capfd.readouterr(),
            needles,
            stdout_needles,
            stderr_lines,
        )

    return run


class AnnouncesFirstPass:
    """Delegates to the capture and drops a marker once `passed probe a` is written."""

    def __init__(self, capture, marker):
        self._capture = capture
        self._marker = marker

    def write(self, text):
        written = self._capture.write(text)
        if "passed probe a" in text:
            self._marker.touch()
        return written

    def __getattr__(self, name):
        return getattr(self._capture, name)


@pytest.fixture
def run_interrupted(git, rebase_script_main, capfd, monkeypatch, tmp_path):
    def run(root, sig):
        before = git.must(root, "rev-parse", "HEAD")
        marker = tmp_path / "first-pass-echoed"
        wait_for_echo = (
            f"n=0; while ! test -e {marker} && test $n -lt 6000; "
            f"do sleep 0.01; n=$((n+1)); done; "
            f'test -e {marker} || {{ echo "no \'{marker}\' after 60 s: '
            f'the first pass was never echoed" >&2; exit 1; }}'
        )
        command = (
            f"if test -e b.txt; then {wait_for_echo}; "
            f"kill -{sig.name[3:]} {os.getpid()}; exec sleep 30; fi"
        )
        monkeypatch.chdir(root)
        with monkeypatch.context() as patch:
            patch.setattr(sys, "stdout", AnnouncesFirstPass(sys.stdout, marker))
            with pytest.raises(SystemExit) as stopped:
                rebase_script_main(["main", command])
        return observe(git, root, before, stopped.value.code, capfd.readouterr(), ())

    return run


def test_every_commit_passes_and_the_branch_keeps_both_commits_on_top_of_the_base(
    git, base, run_script
):
    root = probe_repo(git, base)

    assert run_script(root, ["main", "true"], ()) == outcome()


def test_second_commit_failing_exits_1_names_it_and_restores_the_branch(
    git, base, run_script
):
    root = probe_repo(git, base)

    own_line = "command failed on 'probe b': " + FAIL_WHERE_B_EXISTS

    assert run_script(
        root, ["main", FAIL_WHERE_B_EXISTS], ("probe b",), (), (own_line,)
    ) == outcome(
        exit_code=1,
        passed=("probe a",),
        stderr_found=("probe b",),
        stderr_lines_found=(own_line,),
    )


def test_conflict_on_replay_exits_3_names_the_commit_and_restores_the_branch(
    git, base, run_script
):
    root = probe_repo(git, base)
    conflicting_base(git, root)

    assert run_script(root, ["B2", "true"], ("probe a",)) == outcome(
        exit_code=3, passed=(), stderr_found=("probe a",)
    )


def test_rebase_stopping_for_another_reason_exits_3_and_restores_the_branch(
    git, base, run_script
):
    root = probe_repo(git, base)
    compatible_base_with_stopping_hook(git, root)

    assert run_script(root, ["B2", "true"], ()) == outcome(
        exit_code=3, passed=("probe a",)
    )


def test_success_onto_a_base_that_moved_leaves_the_branch_rebased_onto_it(
    git, base, run_script
):
    root = probe_repo(git, base)
    moved_base(git, root)

    assert run_script(root, ["main", "true"], ()) == outcome(
        head_unchanged=False,
        subjects=("base", "base lib", "moved", "probe a", "probe b"),
    )


def test_refactor_made_after_the_behaviour_lands_in_that_order(git, base, run_script):
    root = probe_repo(git, base, probe_b_file="lib.txt")

    assert run_script(root, ["main", "true"], ()) == outcome()


def test_untracked_files_are_ignored(git, base, run_script):
    root = probe_repo(git, base)
    untracked_file(git, root)

    assert run_script(root, ["main", "true"], ()) == outcome()


def test_run_after_an_interrupted_one_is_refused_and_leaves_the_rebase_alone(
    git, base, run_script
):
    root = probe_repo(git, base)
    rebase_started(git, root)

    assert run_script(
        root, ["main", "script/test"], ("rebase in progress", "git rebase --abort")
    ) == outcome(
        exit_code=2,
        branch="HEAD",
        rebase_in_progress=True,
        subjects=("base", "base lib", "probe a"),
        passed=(),
        stderr_found=("rebase in progress", "git rebase --abort"),
    )


REFUSALS = [
    (
        "a tracked file with an uncommitted change",
        dirty_tracked_file,
        ["main", "script/test"],
        "working tree has changes",
        {"tracked_status": " M lib.txt"},
    ),
    (
        "HEAD detached at probe b",
        detached_at_probe_b,
        ["main", "script/test"],
        "not on a branch",
        {"branch": "HEAD"},
    ),
    (
        "unknown base",
        unchanged,
        ["nosuchref", "script/test"],
        "unknown base nosuchref",
        {},
    ),
    ("no command", unchanged, ["main"], "usage", {}),
    ("empty command", unchanged, ["main", ""], "empty command", {}),
    (
        "S reset to the base",
        reset_to_base,
        ["main", "script/test"],
        "no commits on top of main",
        {"subjects": ("base", "base lib")},
    ),
    (
        "base sharing no history with S",
        unrelated_history,
        ["unrelated", "script/test"],
        "unrelated shares no history with S",
        {},
    ),
    (
        "a rebase already in progress",
        rebase_started,
        ["main", "script/test"],
        "rebase in progress",
        {
            "branch": "HEAD",
            "rebase_in_progress": True,
            "subjects": ("base", "base lib", "probe a"),
        },
    ),
]


@pytest.mark.parametrize(
    "state,args,reason,expected",
    [row[1:] for row in REFUSALS],
    ids=[row[0] for row in REFUSALS],
)
def test_input_it_cannot_act_on_is_refused_before_any_git_write(
    git, base, run_script, state, args, reason, expected
):
    root = probe_repo(git, base)
    state(git, root)

    assert run_script(root, args, (reason,)) == outcome(
        exit_code=2, passed=(), stderr_found=(reason,), **expected
    )


@pytest.mark.parametrize(
    "sig", [signal.SIGTERM, signal.SIGINT], ids=["SIGTERM", "SIGINT"]
)
def test_run_interrupted_by_a_signal_exits_128_plus_it_restores_the_branch_and_leaves_no_rebase(
    git, base, run_interrupted, sig
):
    root = probe_repo(git, base)

    assert run_interrupted(root, sig) == outcome(
        exit_code=128 + sig, passed=("probe a",)
    )


def test_failing_command_output_on_stderr_reaches_the_caller_on_stderr(
    git, base, run_script
):
    root = probe_repo(git, base)

    assert run_script(
        root, ["main", DIAGNOSTIC_COMMAND], ("DIAG-ON-STDERR",)
    ) == outcome(exit_code=1, passed=("probe a",), stderr_found=("DIAG-ON-STDERR",))


def test_failing_command_output_on_stdout_reaches_the_caller_on_stdout(
    git, base, run_script
):
    root = probe_repo(git, base)

    assert run_script(
        root, ["main", DIAGNOSTIC_COMMAND], (), ("DIAG-ON-STDOUT",)
    ) == outcome(exit_code=1, passed=("probe a",), stdout_found=("DIAG-ON-STDOUT",))


def test_git_location_variables_in_the_environment_do_not_reach_the_command(
    git, base, run_script, monkeypatch, tmp_path
):
    root = probe_repo(git, base)
    for name in GIT_LOCATION_VARIABLES:
        monkeypatch.setenv(name, "/nonexistent/" + name)
    seen = tmp_path / "seen"
    pattern = "^\\(" + "\\|".join(GIT_LOCATION_VARIABLES) + "\\)="
    command = f"env | sed -n 's/{pattern}.*/\\1/p' >> {seen}"

    assert run_script(root, ["main", command], ()) == outcome()
    assert seen.read_text() == "", "expected none of the git location variables"


def test_conflict_detail_from_git_reaches_the_caller_on_stderr(git, base, run_script):
    root = probe_repo(git, base)
    conflicting_base(git, root)

    assert run_script(root, ["B2", "true"], ("a.txt",)) == outcome(
        exit_code=3, passed=(), stderr_found=("a.txt",)
    )


def test_linked_worktree_every_commit_passes(git, base, run_script):
    root = linked_worktree(git, base)

    assert run_script(root, ["main", "true"], ()) == outcome()


def test_linked_worktree_second_commit_failing_exits_1_and_restores_the_branch(
    git, base, run_script
):
    root = linked_worktree(git, base)

    assert run_script(root, ["main", FAIL_WHERE_B_EXISTS], ("probe b",)) == outcome(
        exit_code=1, passed=("probe a",), stderr_found=("probe b",)
    )


def test_linked_worktree_rebase_already_in_progress_is_refused(git, base, run_script):
    root = linked_worktree(git, base)
    rebase_started(git, root)

    assert run_script(
        root, ["main", "script/test"], ("rebase in progress",)
    ) == outcome(
        exit_code=2,
        branch="HEAD",
        rebase_in_progress=True,
        subjects=("base", "base lib", "probe a"),
        passed=(),
        stderr_found=("rebase in progress",),
    )


@pytest.mark.skipif(os.geteuid() == 0, reason="chmod does not restrict root")
def test_linked_worktree_where_git_cannot_create_rebase_state_exits_4_and_leaves_the_branch(
    git, base, run_script
):
    root = linked_worktree(git, base)
    admin_dir = Path(git.must(root, "rev-parse", "--absolute-git-dir"))
    admin_dir.chmod(0o555)

    try:
        observed = run_script(root, ["main", "true"], ("could not create temporary",))
    finally:
        admin_dir.chmod(0o755)

    assert observed == outcome(
        exit_code=4, passed=(), stderr_found=("could not create temporary",)
    )


@pytest.mark.parametrize(
    "sig", [signal.SIGTERM, signal.SIGINT], ids=["SIGTERM", "SIGINT"]
)
def test_run_interrupted_by_a_signal_terminates_and_waits_for_the_git_it_started(
    git, base, run_interrupted, git_shim, sig
):
    root = probe_repo(git, base)
    run_interrupted(root, sig)

    # Reading the fake's process is the last resort: the script's try/finally that
    # stops its child leaves no trace in the repo, because the later
    # `git rebase --abort` restores the branch whether or not the child was stopped.
    assert [(c.terminate_called, c.wait_called) for c in git_shim.children] == [
        (True, True)
    ]
