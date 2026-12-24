"""cleanup-landed, in-process: the real script's `main` against a fake git.

Each case builds a repo through the fake (main holding "base", and branch
worktree-agent-3fa9 checked out in .claude/worktrees/agent-3fa9 with "probe a"
and "probe b" on top), loads the script by path, and runs its `main(argv)` in
the repo's directory with its `subprocess` replaced by a shim that answers
every `git` call from the fake (see script_shim.py). It compares one Outcome:
the exit code, the stdout lines, the stderr needles found, and what is left of
branches, worktrees, directories and locks. Real git is not run here: the
fake's answers, and the admin files it writes under <git dir>/worktrees/ that
the script reads itself, are checked against real git by the contract suite in
contract/test_landed_branches.py. The file is small because there is no lower
layer: the script is glue over git (ancestry, cherry, merge-tree, worktree
remove, update-ref), so its behaviour is only visible through git's answers.
Every scenario of the story and every row of its tables is one test.

One thing differs from running the script as a process: it sets SIGPIPE to
the default on the test process, so the handler is put back after every case.
The lock holders are judged by pid on the real process table, as the script
does: a stopped one is a child that has exited, a live one is this process.
"""

import os
import subprocess

import pytest

from dispatch_scripts.cleanup_repos import (
    AGENT,
    FEAT_WT,
    HOLDER_LOCK,
    WT,
    WT_7C21,
    admin_directory_of,
    agent_3fa9_with_gitdir_through_a_symlink,
    agent_7c21_with_gitdir_of_agent_3fa9_pointing_at_it,
    agent_7c21_with_head_naming_the_branch_of_agent_3fa9,
    delete_worktree_directory,
    edit_probe_a_in_its_worktree,
    feature_with_agent_fast_forwarded,
    feature_with_agent_rebased,
    feature_worktree,
    feature_worktree_subdirectory,
    forged_by_agent_7c21,
    head_of,
    head_of_agent_3fa9_written_with_two_spaces,
    kept,
    land_by_merge,
    land_by_rebase_then_merge_the_branch_with_its_merge_commit,
    land_by_rebase_leaving_a_merge_only_edit,
    land_by_rebase,
    land_by_rebase_then_edit,
    land_by_squash,
    land_probe_a_only_by_rebase,
    lock_naming_out_of_range_pid,
    lock_of_agent_7c21_that_cannot_be_read,
    lock_that_cannot_be_read,
    lock_with_live_holder,
    lock_with_stopped_holder,
    lock_with_unnamed_holder,
    lock_without_reason,
    move_worktree_outside,
    observed,
    outcome,
    read_only_admin_directory,
    read_only_worktrees_directory,
    repo,
    snapshot,
    two_more_agents_one_merged_each,
    unchanged,
    worktree_of,
    written_directory_files,
)


@pytest.fixture
def git(fake_git_driver):
    return fake_git_driver


@pytest.fixture
def run_script(git, cleanup_script_main, capfd, monkeypatch):
    def run(root, args, needles=(), cwd=None):
        before_heads, *_ = snapshot(git, root)
        files_before = written_directory_files(root)
        monkeypatch.chdir(cwd or root)
        exit_code = cleanup_script_main(args)
        return observed(
            before_heads,
            snapshot(git, root),
            exit_code,
            capfd.readouterr(),
            needles,
            written_directory_files(root) - files_before,
        )

    return run


@pytest.fixture
def worktree_calls(git_shim, monkeypatch):
    """(subcommand, path) of each worktree unlock, remove and lock the script hands git, in order.

    Read from the call because the effect is not in the outcome: git resolves
    a symlinked path to the same worktree whichever string it is given, so
    the fake answers alike and only the string differs.
    """
    calls = []
    run = git_shim.run

    def recording(argv, **kwargs):
        if argv[1:3] in (
            ["worktree", "unlock"],
            ["worktree", "remove"],
            ["worktree", "lock"],
        ):
            calls.append((argv[2], argv[-1]))
        return run(argv, **kwargs)

    monkeypatch.setattr(git_shim, "run", recording)
    return calls


@pytest.fixture
def failing(git_shim, monkeypatch):
    """failing(call, stderr): a git call whose argv (after `git`) equals `call` exits 128 with stderr.

    The fake cannot lose an object, so the failure is injected at the shim;
    every other call goes on to the fake.
    """
    run = git_shim.run
    injected = []

    def answering(argv, **kwargs):
        for call, stderr in injected:
            if argv[1:] == call:
                return subprocess.CompletedProcess(argv, 128, "", stderr)
        return run(argv, **kwargs)

    monkeypatch.setattr(git_shim, "run", answering)
    return lambda call, stderr: injected.append((call, stderr))


@pytest.fixture
def admin_directory_made_writable_again(base):
    yield
    admin = admin_directory_of(base / "repo")
    if admin.exists():
        admin.chmod(0o755)


@pytest.fixture
def worktrees_directory_made_writable_again(base):
    yield
    worktrees = admin_directory_of(base / "repo").parent
    if worktrees.exists():
        worktrees.chmod(0o755)


def test_branch_merged_into_main_is_removed_with_its_worktree(git, base, run_script):
    root = repo(git, base)
    land_by_merge(git, root)

    assert run_script(root, [AGENT]) == outcome()


def test_rebased_branch_is_removed(git, base, run_script):
    root = repo(git, base)
    land_by_rebase(git, root)

    assert run_script(root, [AGENT]) == outcome()


def test_rebased_branch_whose_files_main_edited_since_is_removed(git, base, run_script):
    root = repo(git, base)
    land_by_rebase_then_edit(git, root)

    assert run_script(root, [AGENT]) == outcome()


def test_branch_with_only_some_commits_on_main_is_kept_and_names_the_rest(
    git, base, run_script
):
    root = repo(git, base)
    land_probe_a_only_by_rebase(git, root)

    assert run_script(root, [AGENT], ("probe a", "probe b")) == kept(
        stdout=("unproven " + AGENT,), stderr_found=("probe b",)
    )


def test_squashed_branch_is_removed(git, base, run_script):
    root = repo(git, base)
    land_by_squash(git, root)

    assert run_script(root, [AGENT]) == outcome()


def test_locked_worktree_whose_holder_has_stopped_is_unlocked_and_removed(
    git, base, run_script
):
    root = repo(git, base)
    land_by_merge(git, root)
    lock_with_stopped_holder(git, root)

    assert run_script(root, [AGENT]) == outcome()


def test_locked_worktree_whose_holder_is_alive_is_kept(git, base, run_script):
    root = repo(git, base)
    land_by_merge(git, root)
    lock_with_live_holder(git, root)

    assert run_script(root, [AGENT], ("locked",)) == kept(
        stdout=("in-use " + AGENT,), stderr_found=("locked",), locks=(HOLDER_LOCK,)
    )


@pytest.mark.parametrize(
    "lock, kept_lock",
    [
        pytest.param(
            lock_with_unnamed_holder,
            (WT, "held by a session"),
            id="reason names no pid",
        ),
        pytest.param(lock_without_reason, (WT, ""), id="no reason"),
        pytest.param(
            lock_naming_out_of_range_pid,
            HOLDER_LOCK,
            id="reason names a pid no process can have",
        ),
        pytest.param(
            lock_that_cannot_be_read,
            (WT, "<unreadable>"),
            id="lock file cannot be read",
        ),
    ],
)
def test_lock_whose_holder_cannot_be_told_is_kept(
    git, base, run_script, lock, kept_lock
):
    root = repo(git, base)
    land_by_merge(git, root)
    lock(git, root)

    assert run_script(root, [AGENT]) == kept(
        stdout=("in-use " + AGENT,), locks=(kept_lock,)
    )


def test_work_not_on_main_is_kept_and_named(git, base, run_script):
    root = repo(git, base)

    assert run_script(root, [AGENT], ("probe b",)) == kept(
        stdout=("unproven " + AGENT,), stderr_found=("probe b",)
    )


def test_worktree_with_uncommitted_changes_is_kept(git, base, run_script):
    root = repo(git, base)
    land_by_merge(git, root)
    edit_probe_a_in_its_worktree(git, root)

    assert run_script(root, [AGENT], ("--force",)) == kept(
        stdout=("refused " + AGENT,), stderr_found=("--force",)
    )


def test_stopped_lock_is_restored_when_git_refuses_to_remove_the_worktree(
    git, base, run_script
):
    root = repo(git, base)
    land_by_merge(git, root)
    lock_with_stopped_holder(git, root)
    edit_probe_a_in_its_worktree(git, root)

    assert run_script(root, [AGENT], ("--force",)) == kept(
        stdout=("refused " + AGENT,),
        stderr_found=("--force",),
        locks=(HOLDER_LOCK,),
    )


def test_worktree_whose_directory_is_gone_leaves_no_record(git, base, run_script):
    root = repo(git, base)
    land_by_merge(git, root)
    delete_worktree_directory(git, root)

    assert run_script(root, [AGENT]) == outcome()


def test_unknown_branch_is_reported_as_gone(git, base, run_script):
    root = repo(git, base)

    assert run_script(root, ["worktree-agent-0000"]) == kept(
        exit_code=0, stdout=("gone worktree-agent-0000",)
    )


def test_branch_merged_into_the_feature_branch_is_removed_with_into(
    git, base, run_script
):
    root = repo(git, base)
    feature_with_agent_fast_forwarded(git, root)

    assert run_script(root, ["--into", "feat", AGENT]) == outcome(
        branches=("feat", "main"),
        worktrees=(FEAT_WT,),
        dirs=(FEAT_WT,),
    )


def test_branch_only_rebased_onto_the_feature_branch_is_kept_with_into(
    git, base, run_script
):
    root = repo(git, base)
    feature_with_agent_rebased(git, root)

    assert run_script(root, ["--into", "feat", AGENT], ("is not on feat",)) == kept(
        stdout=("unproven " + AGENT,),
        stderr_found=("is not on feat",),
        branches=("feat", "main", AGENT),
        worktrees=(WT, FEAT_WT),
        dirs=(WT, FEAT_WT),
    )


@pytest.mark.parametrize(
    "start",
    [
        pytest.param(feature_worktree, id="feature worktree"),
        pytest.param(feature_worktree_subdirectory, id="subdirectory of it"),
    ],
)
def test_run_from_another_worktree_removes_the_branch(git, base, run_script, start):
    root = repo(git, base)
    cwd = start(git, root)
    git.must(cwd, "merge", "-q", "--ff-only", AGENT)

    assert run_script(root, ["--into", "feat", AGENT], cwd=cwd) == outcome(
        branches=("feat", "main"),
        worktrees=(FEAT_WT,),
        dirs=(FEAT_WT,),
    )


def test_several_branches_in_one_call_are_each_cleaned_or_kept(git, base, run_script):
    root = repo(git, base)
    two_more_agents_one_merged_each(git, root)
    names = [AGENT, "worktree-agent-7c21", "worktree-agent-9e04"]

    assert run_script(root, names, ("probe c",)) == outcome(
        exit_code=1,
        stdout=(
            "removed " + AGENT,
            "unproven worktree-agent-7c21",
            "removed worktree-agent-9e04",
        ),
        stderr_found=("probe c",),
        branches=("main", "worktree-agent-7c21"),
        worktrees=(".claude/worktrees/agent-7c21",),
        dirs=(".claude/worktrees/agent-7c21",),
    )


@pytest.mark.parametrize(
    "args, reason",
    [
        pytest.param([], "usage", id="no branch"),
        pytest.param([AGENT, "-D"], "not a branch name", id=AGENT + " -D"),
        pytest.param([AGENT, "a;b"], "not a branch name", id=AGENT + " a;b"),
        pytest.param([AGENT, "a..b"], "not a branch name", id=AGENT + " a..b"),
        pytest.param([AGENT, "main"], "refuses to delete main", id=AGENT + " main"),
        pytest.param(
            ["--into", AGENT, AGENT],
            "target is the branch itself",
            id="--into " + AGENT + " " + AGENT,
        ),
        pytest.param(
            ["--into", "nope", AGENT],
            "target nope not found",
            id="--into nope " + AGENT,
        ),
        pytest.param(["Main"], "differs only in case", id="Main"),
        pytest.param(
            ["Worktree-Agent-3fa9"],
            "differs only in case",
            id="Worktree-Agent-3fa9",
        ),
        pytest.param(
            ["--into", AGENT, "Worktree-Agent-3fa9"],
            "differs only in case",
            id="--into " + AGENT + " Worktree-Agent-3fa9",
        ),
    ],
)
def test_input_it_cannot_act_on_is_refused_before_any_write(
    git, base, run_script, args, reason
):
    root = repo(git, base)
    land_by_merge(git, root)

    assert run_script(root, args, (reason,)) == kept(
        exit_code=2, stderr_found=(reason,)
    )


def test_branch_checked_out_outside_claude_worktrees_is_refused(git, base, run_script):
    root = repo(git, base)
    land_by_merge(git, root)
    move_worktree_outside(git, root)

    assert run_script(
        root, [AGENT], ("worktree is outside .claude/worktrees",)
    ) == kept(
        exit_code=2,
        stderr_found=("worktree is outside .claude/worktrees",),
        worktrees=("../elsewhere",),
        dirs=(),
    )


def test_run_from_inside_the_worktree_it_would_remove_is_refused(git, base, run_script):
    root = repo(git, base)
    land_by_merge(git, root)

    assert run_script(
        root, [AGENT], ("refuses to remove its own worktree",), cwd=worktree_of(root)
    ) == kept(exit_code=2, stderr_found=("refuses to remove its own worktree",))


def test_worktree_whose_admin_gitdir_names_another_worktree_is_kept_with_both(
    git, base, run_script
):
    root = repo(git, base)
    agent_7c21_with_gitdir_of_agent_3fa9_pointing_at_it(git, root)
    land_by_merge(git, root)

    assert run_script(root, [AGENT]) == kept(
        stdout=("in-use " + AGENT,),
        branches=("main", AGENT, "worktree-agent-7c21"),
        worktrees=(WT_7C21, WT_7C21),
        dirs=(WT, WT_7C21),
    )


def test_branch_checked_out_in_two_worktrees_is_kept_with_both_and_the_live_lock(
    git, base, run_script
):
    root = repo(git, base)
    agent_7c21_with_head_naming_the_branch_of_agent_3fa9(git, root)
    land_by_merge(git, root)
    lock_with_live_holder(git, root)

    assert run_script(root, [AGENT]) == kept(
        stdout=("in-use " + AGENT,),
        branches=("main", AGENT, "worktree-agent-7c21"),
        worktrees=(WT, WT_7C21),
        dirs=(WT, WT_7C21),
        locks=(HOLDER_LOCK,),
    )


def files_of_agent(root):
    """Every path in AGENT's worktree and admin directory, each file with its bytes."""
    return {
        str(path.relative_to(root)): path.read_bytes() if path.is_file() else None
        for directory in (worktree_of(root), admin_directory_of(root))
        for path in directory.rglob("*")
    }


@pytest.mark.skipif(os.geteuid() == 0, reason="chmod does not restrict root")
@pytest.mark.parametrize(
    "lock, make_read_only, folder, kept_locks",
    [
        pytest.param(
            unchanged,
            read_only_admin_directory,
            ".git/worktrees/agent-3fa9",
            (),
            id="unwritable admin directory is named and nothing changes",
        ),
        # The newline: every admin directory's path starts with this folder's.
        pytest.param(
            unchanged,
            read_only_worktrees_directory,
            ".git/worktrees\n",
            (),
            id="unwritable worktrees folder is named and nothing changes",
        ),
        pytest.param(
            lock_with_stopped_holder,
            read_only_worktrees_directory,
            ".git/worktrees\n",
            (HOLDER_LOCK,),
            id="unwritable worktrees folder keeps a stopped holder's lock",
        ),
    ],
)
def test_cleanup_the_repo_will_not_let_it_write_is_blocked(
    git,
    base,
    run_script,
    admin_directory_made_writable_again,
    worktrees_directory_made_writable_again,
    lock,
    make_read_only,
    folder,
    kept_locks,
):
    root = repo(git, base)
    land_by_merge(git, root)
    lock(git, root)
    make_read_only(git, root)
    named = f"{root}/{folder}"
    before = files_of_agent(root)

    assert (run_script(root, [AGENT], (named,)), files_of_agent(root)) == (
        kept(stdout=("blocked " + AGENT,), stderr_found=(named,), locks=kept_locks),
        before,
    )


def test_writable_repo_still_removes_the_branch_and_leaves_no_probe_file(
    git, base, run_script
):
    root = repo(git, base)
    land_by_merge(git, root)

    assert run_script(root, [AGENT]) == outcome()


FORGED_LOCK = (WT, "claude agent agent-7c21 (pid N)")


@pytest.mark.parametrize(
    "head, gitdir",
    [
        pytest.param(
            f"ref: refs/heads/ {AGENT}\n", "{wt}/x\n", id="space after refs/heads/"
        ),
        pytest.param(
            f"ref: refs/heads/\t{AGENT}\n", "{wt}/x\n", id="tab after refs/heads/"
        ),
        pytest.param(
            f"ref: refs/heads/{AGENT}\u00a0\n",
            "{wt}/x\n",
            id="trailing no-break space",
        ),
        pytest.param(
            f"ref: refs/heads/ {AGENT}\n",
            ".claude/worktrees/agent-3fa9/.git\n",
            id="space after refs/heads/ and a relative gitdir",
        ),
    ],
)
def test_worktree_whose_admin_dir_another_agent_forged_to_name_it_is_kept_with_its_live_lock(
    git, base, run_script, head, gitdir
):
    root = repo(git, base)
    land_by_merge(git, root)
    forged_by_agent_7c21(head, gitdir)(git, root)
    lock_with_live_holder(git, root)

    assert run_script(root, [AGENT]) == kept(
        stdout=("in-use " + AGENT,),
        branches=("main", AGENT, "worktree-agent-7c21"),
        worktrees=(WT, WT),
        dirs=(WT, WT_7C21),
        locks=(HOLDER_LOCK, FORGED_LOCK),
    )


@pytest.mark.skipif(os.geteuid() == 0, reason="chmod does not restrict root")
def test_branch_whose_own_admin_head_the_script_cannot_read_is_kept_when_the_listing_fails(
    git, base, run_script
):
    root = repo(git, base)
    land_by_merge(git, root)
    head_of_agent_3fa9_written_with_two_spaces(git, root)
    lock_with_live_holder(git, root)
    lock_of_agent_7c21_that_cannot_be_read(git, root)

    assert run_script(root, [AGENT]) == kept(
        stdout=("in-use " + AGENT,),
        branches=("main", AGENT, "worktree-agent-7c21"),
        worktrees=(WT, WT_7C21),
        dirs=(WT, WT_7C21),
        locks=(HOLDER_LOCK, (WT_7C21, "<unreadable>")),
    )


def test_worktree_whose_admin_gitdir_runs_through_a_symlink_is_handed_to_git_as_git_lists_it(
    git, base, run_script, worktree_calls
):
    root = repo(git, base)
    land_by_merge(git, root)
    lock_with_stopped_holder(git, root)
    agent_3fa9_with_gitdir_through_a_symlink(git, root)
    listed = f"{root}/.claude/worktrees/agent-3fa9/link/x"

    run_script(root, [AGENT])

    assert worktree_calls == [("unlock", listed), ("remove", listed), ("lock", listed)]


def test_branch_whose_cherry_fails_is_kept_and_the_failure_named(
    git, base, run_script, failing
):
    root = repo(git, base)
    main, agent = head_of(git, root, "main"), head_of(git, root, AGENT)
    failing(["cherry", main, agent], "fatal: bad object\n")

    assert run_script(
        root, [AGENT], (AGENT + ": git cherry failed: fatal: bad object",)
    ) == kept(
        stdout=("unproven " + AGENT,),
        stderr_found=(AGENT + ": git cherry failed: fatal: bad object",),
    )


def test_branch_whose_only_unlanded_edit_is_in_a_merge_commit_is_kept_and_names_it(
    git, base, run_script
):
    root = repo(git, base)
    land_by_rebase_leaving_a_merge_only_edit(git, root)
    needle = AGENT + " is not on main: Merge fix-x"

    assert run_script(root, [AGENT], (needle,)) == kept(
        stdout=("unproven " + AGENT,),
        stderr_found=(needle,),
        branches=("fix-x", "main", AGENT),
    )


def test_branch_with_a_merge_commit_merged_into_main_is_removed(git, base, run_script):
    root = repo(git, base)
    land_by_rebase_then_merge_the_branch_with_its_merge_commit(git, root)

    assert run_script(root, [AGENT]) == outcome(branches=("fix-x", "main"))


def test_squashed_branch_whose_cherry_fails_is_removed_by_the_merge_tree_check(
    git, base, run_script, failing
):
    root = repo(git, base)
    land_by_squash(git, root)
    main, agent = head_of(git, root, "main"), head_of(git, root, AGENT)
    failing(["cherry", main, agent], "fatal: bad object\n")

    assert run_script(root, [AGENT]) == outcome()


def test_branch_whose_merge_commit_list_cannot_be_read_is_kept(
    git, base, run_script, failing
):
    root = repo(git, base)
    land_by_rebase_leaving_a_merge_only_edit(git, root)
    main, agent = head_of(git, root, "main"), head_of(git, root, AGENT)
    failing(["rev-list", "--merges", main + ".." + agent], "fatal: bad object\n")

    assert run_script(root, [AGENT]) == kept(
        stdout=("unproven " + AGENT,), branches=("fix-x", "main", AGENT)
    )
