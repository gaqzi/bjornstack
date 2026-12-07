"""`git rebase --exec ... <onto>` and `git rebase --abort`, in every state the script meets them.

Each case runs the call, then reads what it left behind (branch, subjects,
tracked status, whether rebase state is on disk, the `done` file the script
reads) into one Outcome. The default Outcome is the run where every exec
passes and the branch ends where it began.
"""

import pytest

from dispatch_scripts.git_driver import streamed, terminated
from dispatch_scripts.repos import (
    FAIL_WHERE_B_EXISTS,
    SEQUENCE_EDITOR,
    compatible_base_with_stopping_hook,
    conflicted_on_probe_a,
    conflicting_base,
    exec_failed_on_probe_b,
    moved_base,
    observed_after,
    outcome,
    probe_repo,
    rebase,
    rebase_started,
    stopped_by_hook,
    unchanged,
)

DIAGNOSTIC_COMMAND = (
    'echo diag-out; echo "warning: diag-err" >&2; ' + FAIL_WHERE_B_EXISTS
)


def test_every_exec_passing_leaves_the_branch_where_it_was_and_no_rebase_state(
    git, base
):
    root = probe_repo(git, base)

    assert observed_after(git, root, *rebase("main", "true")) == outcome()


@pytest.mark.parametrize(
    "setup,argv,expected",
    [
        pytest.param(
            moved_base,
            rebase("main", "true"),
            outcome(subjects=("base", "base lib", "moved", "probe a", "probe b")),
            id="onto a base that moved the commits are replayed on top of it",
        ),
        pytest.param(
            unchanged,
            rebase("main", FAIL_WHERE_B_EXISTS),
            outcome(
                exit_code=1,
                stdout="passed probe a\n",
                stderr="warning: execution failed: test ! -e b.txt\n",
                branch="HEAD",
                rebase_dir_exists=True,
                done=(
                    "pick <sha> # probe a\n"
                    "exec test ! -e b.txt\n"
                    "exec git log -1 --format='passed %s'\n"
                    "pick <sha> # probe b\n"
                    "exec test ! -e b.txt\n"
                ),
            ),
            id="an exec failing on the second commit stops there with its rebase state on disk",
        ),
        pytest.param(
            conflicting_base,
            rebase("B2", "true"),
            outcome(
                exit_code=1,
                stdout="Auto-merging a.txt\nCONFLICT (content): Merge conflict in a.txt\n",
                stderr="error: could not apply <sha>... probe a\n",
                branch="HEAD",
                subjects=("base", "base lib", "B2"),
                status="UU a.txt\n",
                rebase_dir_exists=True,
                done="pick <sha> # probe a\n",
            ),
            id="a conflict on the first commit stops before it with the path unmerged",
        ),
        pytest.param(
            compatible_base_with_stopping_hook,
            rebase("B2", "true"),
            outcome(
                exit_code=1,
                stdout="passed probe a\n",
                stderr="error: 'prepare-commit-msg' hook failed\n",
                branch="HEAD",
                subjects=("base", "base lib", "B2", "probe a"),
                status="A  b.txt\n",
                rebase_dir_exists=True,
                done=(
                    "pick <sha> # probe a\n"
                    "exec true\n"
                    "exec git log -1 --format='passed %s'\n"
                    "pick <sha> # probe b\n"
                ),
            ),
            id="a prepare-commit-msg hook rejecting the second commit stops the rebase",
        ),
        pytest.param(
            unchanged,
            rebase("main", DIAGNOSTIC_COMMAND),
            outcome(
                exit_code=1,
                stdout="diag-out\npassed probe a\ndiag-out\n",
                stderr=(
                    "warning: diag-err\n"
                    "warning: diag-err\n"
                    "warning: execution failed: " + DIAGNOSTIC_COMMAND + "\n"
                ),
                branch="HEAD",
                rebase_dir_exists=True,
                done=(
                    "pick <sha> # probe a\n"
                    "exec " + DIAGNOSTIC_COMMAND + "\n"
                    "exec git log -1 --format='passed %s'\n"
                    "pick <sha> # probe b\n"
                    "exec " + DIAGNOSTIC_COMMAND + "\n"
                ),
            ),
            id="an exec's own stdout and stderr pass through when it fails on probe b",
        ),
        pytest.param(
            rebase_started,
            rebase("main", "true"),
            outcome(
                exit_code=128,
                stdout="",
                stderr="fatal: It seems that there is already a rebase-merge directory, and\n",
                branch="HEAD",
                subjects=("base", "base lib", "probe a"),
                rebase_dir_exists=True,
                done="pick <sha> # probe a\nexec false\n",
            ),
            id="a rebase while one is already in progress exits 128 and leaves it alone",
        ),
    ],
)
def test_rebase_leaves_this_outcome(git, base, setup, argv, expected):
    root = probe_repo(git, base)
    setup(git, root)

    assert observed_after(git, root, *argv) == expected


@pytest.mark.parametrize(
    "setup",
    [
        pytest.param(exec_failed_on_probe_b, id="after an exec failed on probe b"),
        pytest.param(conflicted_on_probe_a, id="after a conflict on probe a"),
        pytest.param(stopped_by_hook, id="after the hook stopped it on probe b"),
        pytest.param(rebase_started, id="after an exec failed on probe a"),
    ],
)
def test_rebase_abort_puts_the_branch_back_and_removes_the_rebase_state(
    git, base, setup
):
    root = probe_repo(git, base)
    setup(git, root)

    assert observed_after(git, root, "rebase", "--abort") == outcome(
        stdout="", stderr=""
    )


@pytest.mark.parametrize(
    "setup,argv,expected",
    [
        pytest.param(
            unchanged,
            rebase("main", "true"),
            streamed(),
            id="every exec passing streams the passed lines",
        ),
        pytest.param(
            unchanged,
            rebase("main", FAIL_WHERE_B_EXISTS),
            streamed(
                lines=("passed probe a\n",),
                exit_code=1,
                poll_after_wait=1,
                poll_after_terminate=1,
            ),
            id="an exec failing streams the lines up to it and ends with exit 1",
        ),
        pytest.param(
            conflicting_base,
            rebase("B2", "true"),
            streamed(
                lines=(
                    "Auto-merging a.txt\n",
                    "CONFLICT (content): Merge conflict in a.txt\n",
                ),
                exit_code=1,
                poll_after_wait=1,
                poll_after_terminate=1,
            ),
            id="a conflict streams git's stdout and ends with exit 1",
        ),
    ],
)
def test_popen_of_a_rebase_streams_stdout_lines_and_reports_its_exit_after_wait_and_terminate(
    git, base, setup, argv, expected
):
    root = probe_repo(git, base)
    setup(git, root)

    assert git.stream(root, *argv, env={"GIT_SEQUENCE_EDITOR": ":"}) == expected


def blocking_command(marker, only_where_b_exists):
    """An exec that writes its pid to marker and then sleeps until it is killed."""
    block = f"echo $$ > {marker}; exec sleep 30"
    return f"if test -e b.txt; then {block}; fi" if only_where_b_exists else block


BLOCKED_EXECS = [
    pytest.param(
        False,
        0,
        terminated(),
        outcome(
            stdout="",
            stderr="",
            branch="HEAD",
            subjects=("base", "base lib", "probe a"),
            rebase_dir_exists=True,
            done=(
                "pick <sha> # probe a\n"
                "exec echo $$ > <tmp>/blocked.pid; exec sleep 30\n"
            ),
        ),
        id="blocked in the exec on the first commit",
    ),
    pytest.param(
        True,
        1,
        terminated(lines=("passed probe a\n",)),
        outcome(
            stdout="",
            stderr="",
            branch="HEAD",
            rebase_dir_exists=True,
            done=(
                "pick <sha> # probe a\n"
                "exec if test -e b.txt; then echo $$ > <tmp>/blocked.pid; exec sleep 30; fi\n"
                "exec git log -1 --format='passed %s'\n"
                "pick <sha> # probe b\n"
                "exec if test -e b.txt; then echo $$ > <tmp>/blocked.pid; exec sleep 30; fi\n"
            ),
        ),
        id="blocked in the exec on the second commit after the first passed",
    ),
]


@pytest.mark.parametrize("only_on_b,read,expected,left", BLOCKED_EXECS)
def test_terminating_a_streamed_rebase_blocked_in_an_exec_ends_it_with_sigterm(
    git, base, only_on_b, read, expected, left
):
    root = probe_repo(git, base)
    command = blocking_command(base / "blocked.pid", only_on_b)

    assert (
        git.terminate_streamed(
            root,
            *rebase("main", command),
            marker=base / "blocked.pid",
            read=read,
            env=SEQUENCE_EDITOR,
        )
        == expected
    )


@pytest.mark.parametrize("only_on_b,read,expected,left", BLOCKED_EXECS)
def test_a_terminated_rebase_leaves_its_state_on_disk_at_the_blocked_exec(
    git, base, only_on_b, read, expected, left
):
    root = probe_repo(git, base)
    command = blocking_command(base / "blocked.pid", only_on_b)
    git.terminate_streamed(
        root,
        *rebase("main", command),
        marker=base / "blocked.pid",
        read=read,
        env=SEQUENCE_EDITOR,
    )

    assert (
        observed_after(git, root, "status", "--porcelain", "--untracked-files=no")
        == left
    )


@pytest.mark.parametrize("only_on_b,read,expected,left", BLOCKED_EXECS)
def test_rebase_abort_after_a_terminated_rebase_puts_the_branch_back(
    git, base, only_on_b, read, expected, left
):
    root = probe_repo(git, base)
    command = blocking_command(base / "blocked.pid", only_on_b)
    git.terminate_streamed(
        root,
        *rebase("main", command),
        marker=base / "blocked.pid",
        read=read,
        env=SEQUENCE_EDITOR,
    )

    assert observed_after(git, root, "rebase", "--abort") == outcome(
        stdout="", stderr=""
    )
