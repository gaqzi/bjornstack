"""The read-only git calls the script makes, in every repo state they meet.

Each row is one call form in one state, with its exit code and its stdout and
stderr as git gives them (shas, tmp paths normalised). The first table is the
default state: the probe repo with S checked out.
"""

import pytest

from dispatch_scripts.git_driver import observation
from dispatch_scripts.repos import (
    conflicted_on_probe_a,
    conflicting_base,
    detached_at_probe_b,
    dirty_tracked_file,
    exec_failed_on_probe_b,
    probe_repo,
    reset_to_base,
    stopped_by_hook,
    unchanged,
    unrelated_history,
    untracked_file,
)

AMBIGUOUS = "fatal: ambiguous argument '%s': unknown revision or path not in the working tree.\n"

ON_S = [
    pytest.param(
        ["rev-parse", "HEAD"], observation(stdout="<sha>\n"), id="rev-parse HEAD"
    ),
    pytest.param(
        ["rev-parse", "--abbrev-ref", "HEAD"],
        observation(stdout="S\n"),
        id="rev-parse --abbrev-ref HEAD names the branch",
    ),
    pytest.param(
        ["rev-parse", "--git-path", "rebase-merge"],
        observation(stdout=".git/rebase-merge\n"),
        id="rev-parse --git-path rebase-merge is relative in the main worktree",
    ),
    pytest.param(
        ["rev-parse", "--git-path", "rebase-apply"],
        observation(stdout=".git/rebase-apply\n"),
        id="rev-parse --git-path rebase-apply is relative in the main worktree",
    ),
    pytest.param(
        ["rev-parse", "--absolute-git-dir"],
        observation(stdout="<tmp>/repo/.git\n"),
        id="rev-parse --absolute-git-dir",
    ),
    pytest.param(
        ["rev-parse", "--verify", "--quiet", "main^{commit}"],
        observation(stdout="<sha>\n"),
        id="rev-parse --verify --quiet of a known base prints its sha",
    ),
    pytest.param(
        ["rev-parse", "--verify", "--quiet", "nosuch^{commit}"],
        observation(exit_code=1),
        id="rev-parse --verify --quiet of an unknown base exits 1 and is silent",
    ),
    pytest.param(
        ["symbolic-ref", "-q", "--short", "HEAD"],
        observation(stdout="S\n"),
        id="symbolic-ref on a branch",
    ),
    pytest.param(
        ["status", "--porcelain", "--untracked-files=no"],
        observation(),
        id="status of a clean tree is empty",
    ),
    pytest.param(
        ["merge-base", "main", "HEAD"],
        observation(stdout="<sha>\n"),
        id="merge-base of main and HEAD",
    ),
    pytest.param(
        ["merge-base", "nosuch", "HEAD"],
        observation(exit_code=128, stderr="fatal: Not a valid object name nosuch\n"),
        id="merge-base with an unknown ref exits 128",
    ),
    pytest.param(
        ["rev-list", "--count", "main..HEAD"],
        observation(stdout="2\n"),
        id="rev-list --count of the commits on top of main",
    ),
    pytest.param(
        ["rev-list", "--count", "HEAD..main"],
        observation(stdout="0\n"),
        id="rev-list --count of the commits main has that HEAD lacks",
    ),
    pytest.param(
        ["log", "-1", "--format=%s"],
        observation(stdout="probe b\n"),
        id="log -1 --format=%s is the head subject",
    ),
    pytest.param(
        ["log", "-1", "--format=passed %s"],
        observation(stdout="passed probe b\n"),
        id="log -1 with the passed format",
    ),
    pytest.param(
        ["log", "-1", "--format=%s", "nosuch"],
        observation(exit_code=128, stderr=AMBIGUOUS % "nosuch"),
        id="log -1 of an unknown rev exits 128",
    ),
    pytest.param(
        ["log", "-1", "--format=%s", "REBASE_HEAD"],
        observation(exit_code=128, stderr=AMBIGUOUS % "REBASE_HEAD"),
        id="log -1 of REBASE_HEAD with no rebase running exits 128",
    ),
    pytest.param(
        ["log", "--format=%s", "--reverse"],
        observation(stdout="base\nbase lib\nprobe a\nprobe b\n"),
        id="log --reverse lists the subjects oldest first",
    ),
    pytest.param(
        ["diff", "--name-only", "--diff-filter=U"],
        observation(),
        id="diff of unmerged paths with none is empty",
    ),
    pytest.param(
        ["rebase", "--abort"],
        observation(exit_code=128, stderr="fatal: no rebase in progress\n"),
        id="rebase --abort with no rebase running exits 128",
    ),
]


@pytest.mark.parametrize("argv,expected", ON_S)
def test_a_call_on_the_probe_repo_with_s_checked_out_answers_as_git_does(
    git, base, argv, expected
):
    root = probe_repo(git, base)

    assert git.run(root, *argv) == expected


@pytest.mark.parametrize(
    "setup,argv,expected",
    [
        pytest.param(
            dirty_tracked_file,
            ["status", "--porcelain", "--untracked-files=no"],
            observation(stdout=" M lib.txt\n"),
            id="status with a tracked file edited",
        ),
        pytest.param(
            untracked_file,
            ["status", "--porcelain", "--untracked-files=no"],
            observation(),
            id="status ignores an untracked file",
        ),
        pytest.param(
            detached_at_probe_b,
            ["symbolic-ref", "-q", "--short", "HEAD"],
            observation(exit_code=1),
            id="symbolic-ref with HEAD detached exits 1 and is silent",
        ),
        pytest.param(
            detached_at_probe_b,
            ["rev-parse", "--abbrev-ref", "HEAD"],
            observation(stdout="HEAD\n"),
            id="rev-parse --abbrev-ref with HEAD detached prints HEAD",
        ),
        pytest.param(
            detached_at_probe_b,
            ["log", "-1", "--format=%s"],
            observation(stdout="probe b\n"),
            id="log -1 with HEAD detached is the commit it sits on",
        ),
        pytest.param(
            reset_to_base,
            ["rev-list", "--count", "main..HEAD"],
            observation(stdout="0\n"),
            id="rev-list --count with S reset to the base is 0",
        ),
        pytest.param(
            reset_to_base,
            ["log", "--format=%s", "--reverse"],
            observation(stdout="base\nbase lib\n"),
            id="log --reverse with S reset to the base",
        ),
        pytest.param(
            unrelated_history,
            ["merge-base", "unrelated", "HEAD"],
            observation(exit_code=1),
            id="merge-base of unrelated histories exits 1 and is silent",
        ),
        pytest.param(
            unrelated_history,
            ["rev-list", "--count", "unrelated..HEAD"],
            observation(stdout="4\n"),
            id="rev-list --count against unrelated history counts every commit",
        ),
        pytest.param(
            unrelated_history,
            ["rev-parse", "--verify", "--quiet", "unrelated^{commit}"],
            observation(stdout="<sha>\n"),
            id="rev-parse --verify --quiet of the unrelated branch prints its sha",
        ),
        pytest.param(
            conflicting_base,
            ["rev-list", "--count", "B2..HEAD"],
            observation(stdout="2\n"),
            id="rev-list --count against a base that diverged counts the commits on S",
        ),
        pytest.param(
            conflicting_base,
            ["rev-parse", "--verify", "--quiet", "B2^{commit}"],
            observation(stdout="<sha>\n"),
            id="rev-parse --verify --quiet of the diverged base prints its sha",
        ),
        pytest.param(
            conflicting_base,
            ["merge-base", "B2", "HEAD"],
            observation(stdout="<sha>\n"),
            id="merge-base of the diverged base and HEAD",
        ),
        pytest.param(
            conflicted_on_probe_a,
            ["diff", "--name-only", "--diff-filter=U"],
            observation(stdout="a.txt\n"),
            id="diff of unmerged paths during a conflict names the file",
        ),
        pytest.param(
            conflicted_on_probe_a,
            ["log", "-1", "--format=%s", "REBASE_HEAD"],
            observation(stdout="probe a\n"),
            id="log -1 of REBASE_HEAD during a conflict is the commit that stopped",
        ),
        pytest.param(
            stopped_by_hook,
            ["log", "-1", "--format=%s", "REBASE_HEAD"],
            observation(stdout="probe b\n"),
            id="log -1 of REBASE_HEAD after the hook stopped a pick is that commit",
        ),
        pytest.param(
            exec_failed_on_probe_b,
            ["log", "-1", "--format=%s", "HEAD"],
            observation(stdout="probe b\n"),
            id="log -1 of HEAD after an exec failed is the commit it ran on",
        ),
        pytest.param(
            exec_failed_on_probe_b,
            ["log", "-1", "--format=%s", "REBASE_HEAD"],
            observation(exit_code=128, stderr=AMBIGUOUS % "REBASE_HEAD"),
            id="log -1 of REBASE_HEAD after an exec failed exits 128, since no pick stopped",
        ),
        pytest.param(
            unchanged,
            ["rev-parse", "--verify", "--quiet", "S^{commit}"],
            observation(stdout="<sha>\n"),
            id="rev-parse --verify --quiet of the branch it is on prints its sha",
        ),
    ],
)
def test_a_call_in_another_repo_state_answers_as_git_does(
    git, base, setup, argv, expected
):
    root = probe_repo(git, base)
    setup(git, root)

    assert git.run(root, *argv) == expected
