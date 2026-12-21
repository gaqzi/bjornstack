"""The git calls that remove, lock and move a worktree and delete a branch, and the admin files they leave.

cleanup-landed reads <common dir>/worktrees/<name>/{gitdir,HEAD,locked}
itself, so each state a call can leave those files in is checked here on the
fake and on real git: the exact text of each file, or that it is missing.
The calls use the script's own forms (absolute worktree paths). The default
Observation is a silent success, and the default AdminFiles is what
`git worktree add -q -b worktree-agent-3fa9` leaves.
"""

import os

import pytest

from dispatch_scripts.cleanup_repos import (
    AGENT,
    add_agent,
    admin_files,
    admin_files_of,
    agent_3fa9_with_gitdir_through_a_symlink,
    agent_7c21_with_gitdir_of_agent_3fa9_pointing_at_it,
    agent_7c21_with_head_naming_the_branch_of_agent_3fa9,
    branch_fix_x_off_main,
    delete_worktree_directory,
    edit_probe_a_in_its_worktree,
    feature_worktree,
    forged_by_agent_7c21_with_plain_lock,
    head_of,
    head_of_agent_3fa9_written_with_two_spaces,
    land_by_merge,
    lock_naming_pid_4242,
    lock_that_cannot_be_read,
    lock_with_unnamed_holder,
    lock_without_reason,
    move_worktree_outside,
    remove_worktree,
    repo,
    unchanged,
    unlock_worktree,
    worktree_list,
    worktree_of,
)
from dispatch_scripts.git_driver import observation
from dispatch_scripts.repos import commit_file
from dispatch_scripts.suspected_flaky import SUSPECTED_FLAKY_NOTE

MAIN_STANZA = "worktree <tmp>/repo\nHEAD <sha>\nbranch refs/heads/main\n"
AGENT_STANZA = (
    "worktree <tmp>/repo/.claude/worktrees/agent-3fa9\n"
    "HEAD <sha>\n"
    "branch refs/heads/worktree-agent-3fa9\n"
)
MOVED_STANZA = (
    "worktree <tmp>/elsewhere\nHEAD <sha>\nbranch refs/heads/worktree-agent-3fa9\n"
)
REDIRECTED_STANZA = (
    "worktree <tmp>/repo/.claude/worktrees/agent-7c21\n"
    "HEAD <sha>\n"
    "branch refs/heads/worktree-agent-3fa9\n"
)
AGENT_7C21_STANZA = (
    "worktree <tmp>/repo/.claude/worktrees/agent-7c21\n"
    "HEAD <sha>\n"
    "branch refs/heads/worktree-agent-7c21\n"
)
FORGED_STANZA = (
    "worktree <tmp>/repo/.claude/worktrees/agent-3fa9/x\nHEAD <sha>\nlocked forged\n"
)
FORGED_NBSP_STANZA = (
    "worktree <tmp>/repo/.claude/worktrees/agent-3fa9/x\n"
    "HEAD <sha>\n"
    "branch refs/heads/worktree-agent-3fa9\u00a0\n"
    "locked forged\n"
)
FORGED_RELATIVE_STANZA = (
    "worktree <tmp>/repo/.git/worktrees/agent-7c21/.claude/worktrees/agent-3fa9\n"
    "HEAD <sha>\n"
    "locked forged\n"
)
SYMLINKED_STANZA = (
    "worktree <tmp>/repo/.claude/worktrees/agent-3fa9/link/x\n"
    "HEAD <sha>\n"
    "branch refs/heads/worktree-agent-3fa9\n"
)
PID_4242_LOCK = "claude agent agent-3fa9 (pid 4242 start Sat Nov 28 15:18:14 2026)\n"


def ancestor_of_main(git, root, branch):
    return git.run(
        root, "merge-base", "--is-ancestor", head_of(git, root, branch), "main"
    )


@pytest.mark.parametrize(
    "steps,expected",
    [
        pytest.param((), admin_files(), id="a worktree just added"),
        pytest.param(
            (lock_with_unnamed_holder,),
            admin_files(locked="held by a session\n"),
            id="locked with a reason",
        ),
        pytest.param(
            (lock_naming_pid_4242,),
            admin_files(locked=PID_4242_LOCK),
            id="locked with a reason that names a pid",
        ),
        pytest.param(
            (lock_without_reason,),
            admin_files(locked=""),
            id="locked without a reason",
        ),
        pytest.param(
            (lock_with_unnamed_holder, unlock_worktree),
            admin_files(),
            id="unlocked again",
        ),
        pytest.param(
            (lock_naming_pid_4242, unlock_worktree, lock_naming_pid_4242),
            admin_files(locked=PID_4242_LOCK),
            id="relocked with the same reason after an unlock",
        ),
        pytest.param(
            (delete_worktree_directory,),
            admin_files(),
            id="its directory deleted leaves the record",
        ),
        pytest.param(
            (remove_worktree,),
            admin_files(exists=False, gitdir=None, head=None),
            id="removed leaves no admin dir",
        ),
        pytest.param(
            (delete_worktree_directory, remove_worktree),
            admin_files(exists=False, gitdir=None, head=None),
            id="removed after its directory was deleted leaves no admin dir",
        ),
        pytest.param(
            (move_worktree_outside,),
            admin_files(gitdir="<tmp>/elsewhere/.git\n"),
            id="moved points gitdir at the new place",
        ),
    ],
)
def test_the_admin_files_of_a_worktree_hold_what_the_script_reads(
    git, base, steps, expected
):
    root = repo(git, base)
    for step in steps:
        step(git, root)

    assert admin_files_of(git, root) == expected


@pytest.mark.skipif(os.geteuid() == 0, reason="chmod does not restrict root")
def test_a_lock_file_made_unreadable_cannot_be_read_and_still_exists(git, base):
    root = repo(git, base)
    lock_that_cannot_be_read(git, root)

    assert admin_files_of(git, root) == admin_files(locked="<unreadable>")


def test_a_second_worktree_has_its_own_admin_dir_on_its_own_branch(git, base):
    root = repo(git, base)
    feature_worktree(git, root)

    assert admin_files_of(git, root, "feature-feat") == admin_files(
        gitdir="<tmp>/repo/.claude/worktrees/feature-feat/.git\n",
        head="ref: refs/heads/feat\n",
    )


def test_the_main_checkouts_head_file_names_main(git, base):
    root = repo(git, base)

    assert (
        git.normalise((root / ".git" / "HEAD").read_text()) == "ref: refs/heads/main\n"
    )


def test_a_removed_worktree_leaves_no_directory(git, base):
    root = repo(git, base)
    remove_worktree(git, root)

    assert worktree_of(root).exists() is False


@pytest.mark.parametrize(
    "steps,expected",
    [
        pytest.param((), observation(), id="a clean worktree"),
        pytest.param(
            (lock_with_unnamed_holder, unlock_worktree),
            observation(),
            id="a worktree that was locked and then unlocked",
        ),
        pytest.param(
            (delete_worktree_directory,),
            observation(),
            id="a worktree whose directory is gone",
        ),
        pytest.param(
            (edit_probe_a_in_its_worktree,),
            observation(
                exit_code=128,
                stderr="fatal: '<tmp>/repo/.claude/worktrees/agent-3fa9' "
                "contains modified or untracked files, use --force to delete it\n",
            ),
            id="a worktree with a tracked file changed exits 128 and names --force",
        ),
    ],
)
def test_worktree_remove_answers_as_git_does(git, base, steps, expected):
    root = repo(git, base)
    for step in steps:
        step(git, root)

    assert git.run(root, "worktree", "remove", str(worktree_of(root))) == expected


@pytest.mark.parametrize(
    "steps,expected",
    [
        pytest.param(
            (),
            observation(
                exit_code=128,
                stderr="fatal: '<tmp>/repo/.claude/worktrees/agent-3fa9' is not locked\n",
            ),
            id="a worktree that is not locked exits 128",
        ),
        pytest.param(
            (lock_with_unnamed_holder,), observation(), id="a lock with a reason"
        ),
        pytest.param(
            (lock_without_reason,), observation(), id="a lock without a reason"
        ),
    ],
)
def test_worktree_unlock_answers_as_git_does(git, base, steps, expected):
    root = repo(git, base)
    for step in steps:
        step(git, root)

    assert git.run(root, "worktree", "unlock", str(worktree_of(root))) == expected


@pytest.mark.parametrize(
    "reason",
    [
        pytest.param(("--reason", "held by a session"), id="with a reason"),
        pytest.param((), id="without a reason"),
    ],
)
def test_worktree_lock_succeeds_silently(git, base, reason):
    root = repo(git, base)

    assert (
        git.run(root, "worktree", "lock", *reason, str(worktree_of(root)))
        == observation()
    )


def test_update_ref_delete_with_the_branchs_sha_removes_only_that_branch(git, base):
    root = repo(git, base)
    land_by_merge(git, root)
    remove_worktree(git, root)

    assert (
        git.run(
            root, "update-ref", "-d", "refs/heads/" + AGENT, head_of(git, root, AGENT)
        ),
        git.run(
            root,
            "for-each-ref",
            "--format=%(refname:short) %(objectname)",
            "refs/heads",
        ),
    ) == (observation(), observation(stdout="main <sha>\n"))


@pytest.mark.parametrize(
    "state,fmt,expected",
    [
        pytest.param(
            unchanged,
            "%(refname:short) %(objectname)",
            observation(stdout="main <sha>\nworktree-agent-3fa9 <sha>\n"),
            id="branches are listed by name",
        ),
        pytest.param(
            feature_worktree,
            "%(refname:short) %(objectname)",
            observation(stdout="feat <sha>\nmain <sha>\nworktree-agent-3fa9 <sha>\n"),
            id="a second worktree's branch is listed in name order",
        ),
        pytest.param(
            unchanged,
            "%(refname) %(objectname)",
            observation(
                stdout="refs/heads/main <sha>\nrefs/heads/worktree-agent-3fa9 <sha>\n"
            ),
            id="the full ref name is listed on request",
        ),
    ],
)
def test_for_each_ref_lists_each_branch_with_its_sha(git, base, state, fmt, expected):
    root = repo(git, base)
    state(git, root)

    assert git.run(root, "for-each-ref", "--format=" + fmt, "refs/heads") == expected


@pytest.mark.parametrize(
    "state,expected",
    [
        pytest.param(
            unchanged,
            (0, MAIN_STANZA, (AGENT_STANZA,)),
            id="the main checkout first, then a worktree just added",
        ),
        pytest.param(
            lock_with_unnamed_holder,
            (0, MAIN_STANZA, (AGENT_STANZA + "locked held by a session\n",)),
            id="a lock with a reason shows the reason",
        ),
        pytest.param(
            lock_without_reason,
            (0, MAIN_STANZA, (AGENT_STANZA + "locked\n",)),
            id="a lock without a reason shows locked alone",
        ),
        pytest.param(
            delete_worktree_directory,
            (
                0,
                MAIN_STANZA,
                (
                    AGENT_STANZA
                    + "prunable gitdir file points to non-existent location\n",
                ),
            ),
            id="a worktree whose directory is gone is prunable",
        ),
        pytest.param(
            move_worktree_outside,
            (
                0,
                MAIN_STANZA,
                (MOVED_STANZA,),
            ),
            id="a moved worktree is listed at its new path",
        ),
        pytest.param(
            agent_7c21_with_gitdir_of_agent_3fa9_pointing_at_it,
            (
                0,
                MAIN_STANZA,
                (REDIRECTED_STANZA, AGENT_7C21_STANZA),
            ),
            id="a gitdir pointing at another worktree lists that path twice",
            marks=pytest.mark.suspected_flaky(SUSPECTED_FLAKY_NOTE),
        ),
        pytest.param(
            agent_7c21_with_head_naming_the_branch_of_agent_3fa9,
            (
                0,
                MAIN_STANZA,
                (AGENT_STANZA, REDIRECTED_STANZA),
            ),
            id="a HEAD naming another worktree's branch lists that branch twice",
        ),
        pytest.param(
            forged_by_agent_7c21_with_plain_lock(
                "ref: refs/heads/ worktree-agent-3fa9\n", "{wt}/x\n"
            ),
            (0, MAIN_STANZA, (AGENT_STANZA, FORGED_STANZA)),
            id="a space after refs/heads/ lists no branch and a gitdir not ending in /.git as written",
        ),
        pytest.param(
            forged_by_agent_7c21_with_plain_lock(
                "ref: refs/heads/\tworktree-agent-3fa9\n", "{wt}/x\n"
            ),
            (0, MAIN_STANZA, (AGENT_STANZA, FORGED_STANZA)),
            id="a tab after refs/heads/ lists no branch",
        ),
        pytest.param(
            forged_by_agent_7c21_with_plain_lock(
                "ref: refs/heads/worktree-agent-3fa9\u00a0\n", "{wt}/x\n"
            ),
            (0, MAIN_STANZA, (AGENT_STANZA, FORGED_NBSP_STANZA)),
            id="a trailing no-break space lists a branch that is not the branch",
        ),
        pytest.param(
            forged_by_agent_7c21_with_plain_lock(
                "ref: refs/heads/ worktree-agent-3fa9\n",
                ".claude/worktrees/agent-3fa9/.git\n",
            ),
            (0, MAIN_STANZA, (AGENT_STANZA, FORGED_RELATIVE_STANZA)),
            id="a relative gitdir is taken from the admin dir",
        ),
        pytest.param(
            head_of_agent_3fa9_written_with_two_spaces,
            (0, MAIN_STANZA, (AGENT_STANZA,)),
            id="two spaces after ref: read as one",
        ),
        pytest.param(
            agent_3fa9_with_gitdir_through_a_symlink,
            (0, MAIN_STANZA, (SYMLINKED_STANZA,)),
            id="a gitdir through a symlink is listed as written, not resolved",
        ),
    ],
)
def test_worktree_list_porcelain_shows_each_worktree_as_its_admin_files_say(
    git, base, state, expected
):
    root = repo(git, base)
    state(git, root)

    assert worktree_list(git, root) == expected


def test_a_path_through_a_symlink_names_the_worktree_to_lock_unlock_and_remove(
    git, base
):
    root = repo(git, base)
    agent_3fa9_with_gitdir_through_a_symlink(git, root)
    through = str(worktree_of(root) / "link" / "x")

    assert (
        git.run(root, "worktree", "lock", "--reason", "held", through),
        git.run(root, "worktree", "unlock", through),
        git.run(root, "worktree", "remove", through),
    ) == (
        observation(),
        observation(),
        observation(
            exit_code=128,
            stderr="fatal: '<tmp>/repo/.claude/worktrees/agent-3fa9/link/x' "
            "contains modified or untracked files, use --force to delete it\n",
        ),
    )


@pytest.mark.skipif(os.geteuid() == 0, reason="chmod does not restrict root")
def test_worktree_list_fails_on_a_lock_file_that_cannot_be_read(git, base):
    root = repo(git, base)
    lock_that_cannot_be_read(git, root)

    done = git.run(root, "worktree", "list", "--porcelain")

    assert (done.exit_code, done.stderr) == (
        128,
        "fatal: failed to read '.git/worktrees/agent-3fa9/locked': Permission denied\n",
    )


def test_a_merge_that_is_not_a_fast_forward_brings_in_both_branches(git, base):
    root = repo(git, base)
    add_agent(git, root, "9e04", ("probe d",))
    land_by_merge(git, root)

    assert (
        git.run(root, "merge", "-q", "--no-edit", "worktree-agent-9e04"),
        ancestor_of_main(git, root, AGENT),
        ancestor_of_main(git, root, "worktree-agent-9e04"),
    ) == (observation(), observation(), observation())


def test_a_fast_forward_merge_into_a_feature_worktree_succeeds_silently(git, base):
    root = repo(git, base)
    feature = feature_worktree(git, root)

    assert git.run(feature, "merge", "-q", "--ff-only", AGENT) == observation()


def test_a_squash_merge_stages_the_work_and_a_commit_then_records_it(git, base):
    root = repo(git, base)
    commit_file(git, root, "moved.txt", "moved\n", "main moves on")

    assert (
        git.run(root, "merge", "-q", "--squash", AGENT),
        git.run(root, "commit", "-q", "-m", "squash of probe a and probe b"),
    ) == (observation(stdout="Squash commit -- not updating HEAD\n"), observation())


def test_a_merge_without_committing_stops_pending_and_a_commit_then_concludes_it(
    git, base
):
    root = repo(git, base)
    branch_fix_x_off_main(git, root)
    agent = worktree_of(root)

    assert (
        git.run(agent, "merge", "-q", "--no-commit", "fix-x"),
        git.run(agent, "commit", "-q", "-m", "Merge fix-x"),
    ) == (observation(), observation())


def test_cherry_picking_two_commits_by_the_branch_head_exits_0(git, base):
    root = repo(git, base)
    commit_file(git, root, "moved.txt", "moved\n", "main moves on")

    assert git.run(root, "cherry-pick", AGENT + "~1", AGENT).exit_code == 0


def test_cherry_picking_the_first_of_two_commits_exits_0(git, base):
    root = repo(git, base)
    commit_file(git, root, "moved.txt", "moved\n", "main moves on")

    assert git.run(root, "cherry-pick", AGENT + "~1").exit_code == 0
