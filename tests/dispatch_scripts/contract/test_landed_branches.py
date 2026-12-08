"""The git reads cleanup-landed makes to prove a branch landed, in each repo state the tests put it in.

Each case runs on the fake and on real git. The script passes a branch's sha,
not its name, to every call after the first; head_of asks for it the way the
script does. Shas are normalised away by the driver, so the one comparison of
shas the script makes (the merge-tree result against main's own tree) is
reduced to a boolean here, as the script reads it. The default Observation is
a silent success.
"""

import pytest

from dispatch_scripts.cleanup_repos import (
    AGENT,
    feature_with_agent_fast_forwarded,
    feature_with_agent_rebased,
    feature_worktree,
    feature_worktree_subdirectory,
    head_of,
    land_by_merge,
    land_by_rebase_leaving_a_merge_only_edit,
    land_by_rebase,
    land_by_rebase_then_edit,
    land_by_squash,
    land_probe_a_only_by_rebase,
    main_checkout,
    repo,
    two_more_agents_one_merged_each,
    unchanged,
)
from dispatch_scripts.git_driver import observation

SEVEN = "worktree-agent-7c21"
NINE = "worktree-agent-9e04"


@pytest.mark.parametrize(
    "ref,expected",
    [
        pytest.param(
            "refs/heads/worktree-agent-3fa9^{commit}",
            observation(stdout="<sha>\n"),
            id="a branch that exists answers its sha",
        ),
        pytest.param(
            "refs/heads/worktree-agent-0000^{commit}",
            observation(exit_code=1),
            id="a branch that does not exist exits 1 and says nothing",
        ),
        pytest.param(
            "main^{commit}",
            observation(stdout="<sha>\n"),
            id="main answers its sha",
        ),
    ],
)
def test_verifying_a_ref_quietly_answers_as_git_does(git, base, ref, expected):
    root = repo(git, base)

    assert git.run(root, "rev-parse", "--verify", "--quiet", ref) == expected


def test_verifying_the_feature_branch_answers_its_sha(git, base):
    root = repo(git, base)
    feature_worktree(git, root)

    assert git.run(
        root, "rev-parse", "--verify", "--quiet", "refs/heads/feat^{commit}"
    ) == observation(stdout="<sha>\n")


@pytest.mark.parametrize(
    "start",
    [
        pytest.param(main_checkout, id="the main checkout"),
        pytest.param(feature_worktree, id="a linked worktree"),
        pytest.param(feature_worktree_subdirectory, id="a subdirectory of it"),
    ],
)
def test_the_common_dir_is_the_main_checkouts_git_dir_from_anywhere(git, base, start):
    root = repo(git, base)
    cwd = start(git, root)

    assert git.run(
        cwd, "rev-parse", "--path-format=absolute", "--git-common-dir"
    ) == observation(stdout="<tmp>/repo/.git\n")


@pytest.mark.parametrize(
    "start,expected",
    [
        pytest.param(
            main_checkout,
            observation(stdout="<tmp>/repo\n"),
            id="the main checkout",
        ),
        pytest.param(
            feature_worktree,
            observation(stdout="<tmp>/repo/.claude/worktrees/feature-feat\n"),
            id="a linked worktree",
        ),
        pytest.param(
            feature_worktree_subdirectory,
            observation(stdout="<tmp>/repo/.claude/worktrees/feature-feat\n"),
            id="a subdirectory of a linked worktree is its root",
        ),
    ],
)
def test_the_toplevel_is_the_root_of_the_worktree_the_call_runs_in(
    git, base, start, expected
):
    root = repo(git, base)
    cwd = start(git, root)

    assert git.run(cwd, "rev-parse", "--show-toplevel") == expected


def test_the_tree_of_main_is_answered_as_a_sha(git, base):
    root = repo(git, base)

    assert git.run(root, "rev-parse", "main^{tree}") == observation(stdout="<sha>\n")


@pytest.mark.parametrize(
    "state,branch,target,expected",
    [
        pytest.param(
            unchanged, AGENT, "main", observation(exit_code=1), id="not landed"
        ),
        pytest.param(
            land_by_merge,
            AGENT,
            "main",
            observation(),
            id="landed by a fast-forward merge",
        ),
        pytest.param(
            two_more_agents_one_merged_each,
            NINE,
            "main",
            observation(),
            id="landed by a merge that is not a fast-forward",
        ),
        pytest.param(
            two_more_agents_one_merged_each,
            SEVEN,
            "main",
            observation(exit_code=1),
            id="a sibling of merged branches that is not landed",
        ),
        pytest.param(
            land_by_rebase,
            AGENT,
            "main",
            observation(exit_code=1),
            id="rebased onto main is not an ancestor",
        ),
        pytest.param(
            land_by_squash,
            AGENT,
            "main",
            observation(exit_code=1),
            id="squashed onto main is not an ancestor",
        ),
        pytest.param(
            feature_with_agent_fast_forwarded,
            AGENT,
            "feat",
            observation(),
            id="fast-forwarded into the feature branch",
        ),
        pytest.param(
            feature_with_agent_rebased,
            AGENT,
            "feat",
            observation(exit_code=1),
            id="rebased onto the feature branch is not an ancestor",
        ),
    ],
)
def test_ancestry_of_a_branch_head_answers_by_exit_code(
    git, base, state, branch, target, expected
):
    root = repo(git, base)
    state(git, root)

    assert (
        git.run(root, "merge-base", "--is-ancestor", head_of(git, root, branch), target)
        == expected
    )


@pytest.mark.parametrize(
    "state,branch,expected",
    [
        pytest.param(
            unchanged,
            AGENT,
            (
                observation(stdout="+ <sha>\n+ <sha>\n"),
                observation(stdout="+ <sha> probe a\n+ <sha> probe b\n"),
            ),
            id="nothing on main marks both commits",
        ),
        pytest.param(
            land_by_merge,
            AGENT,
            (observation(), observation()),
            id="a merged branch has nothing left to list",
        ),
        pytest.param(
            land_by_rebase,
            AGENT,
            (
                observation(stdout="- <sha>\n- <sha>\n"),
                observation(stdout="- <sha> probe a\n- <sha> probe b\n"),
            ),
            id="a rebased branch has both commits marked as on main",
        ),
        pytest.param(
            land_by_rebase_then_edit,
            AGENT,
            (
                observation(stdout="- <sha>\n- <sha>\n"),
                observation(stdout="- <sha> probe a\n- <sha> probe b\n"),
            ),
            id="a rebased branch whose files main edited since is still marked as on main",
        ),
        pytest.param(
            land_probe_a_only_by_rebase,
            AGENT,
            (
                observation(stdout="- <sha>\n+ <sha>\n"),
                observation(stdout="- <sha> probe a\n+ <sha> probe b\n"),
            ),
            id="a branch with only its first commit on main marks the second",
        ),
        pytest.param(
            land_by_squash,
            AGENT,
            (
                observation(stdout="+ <sha>\n+ <sha>\n"),
                observation(stdout="+ <sha> probe a\n+ <sha> probe b\n"),
            ),
            id="a squashed branch still marks both commits",
        ),
        pytest.param(
            two_more_agents_one_merged_each,
            SEVEN,
            (
                observation(stdout="+ <sha>\n"),
                observation(stdout="+ <sha> probe c\n"),
            ),
            id="a branch beside merged ones marks its own commit",
        ),
    ],
)
def test_cherry_against_main_marks_each_commit_plain_and_verbose(
    git, base, state, branch, expected
):
    root = repo(git, base)
    state(git, root)
    sha = head_of(git, root, branch)

    assert (
        git.run(root, "cherry", "main", sha),
        git.run(root, "cherry", "-v", "main", sha),
    ) == expected


def merge_tree_result(git, root, branch):
    """The exit code of the merge, and whether it printed main's own tree (what the script reads)."""
    call = ("merge-tree", "--write-tree", "main", head_of(git, root, branch))
    merged = git.run(root, *call)
    printed = git.must(root, *call)
    return merged.exit_code, printed == git.must(root, "rev-parse", "main^{tree}")


@pytest.mark.parametrize(
    "state,branch,expected",
    [
        pytest.param(
            unchanged, AGENT, (0, False), id="an unlanded branch merges to another tree"
        ),
        pytest.param(
            land_by_merge,
            AGENT,
            (0, True),
            id="a branch landed by merge merges to main's tree",
        ),
        pytest.param(
            land_by_squash,
            AGENT,
            (0, True),
            id="a squashed branch merges to main's tree although main moved",
        ),
        pytest.param(
            land_probe_a_only_by_rebase,
            AGENT,
            (0, False),
            id="a branch with a commit not on main merges to another tree",
        ),
        pytest.param(
            two_more_agents_one_merged_each,
            SEVEN,
            (0, False),
            id="a sibling of merged branches merges to another tree",
        ),
        pytest.param(
            two_more_agents_one_merged_each,
            NINE,
            (0, True),
            id="a branch landed by a merge that is not a fast-forward merges to main's tree",
        ),
    ],
)
def test_merge_tree_of_main_and_a_branch_prints_main_tree_only_when_landed(
    git, base, state, branch, expected
):
    root = repo(git, base)
    state(git, root)

    assert merge_tree_result(git, root, branch) == expected


@pytest.mark.parametrize(
    "state,expected",
    [
        pytest.param(
            feature_with_agent_fast_forwarded,
            observation(),
            id="nothing is left when the feature branch holds the commits",
        ),
        pytest.param(
            feature_with_agent_rebased,
            observation(stdout="probe b\nprobe a\n"),
            id="the commits missing from the feature branch are listed newest first",
        ),
    ],
)
def test_log_of_the_subjects_a_branch_has_beyond_the_feature_branch(
    git, base, state, expected
):
    root = repo(git, base)
    state(git, root)

    assert (
        git.run(root, "log", "--format=%s", "feat.." + head_of(git, root, AGENT))
        == expected
    )


@pytest.mark.parametrize(
    "name,expected",
    [
        pytest.param(
            "nosuch",
            observation(exit_code=128, stderr="fatal: unknown commit nosuch\n"),
            id="an unknown upstream exits 128",
        ),
    ],
)
def test_cherry_of_an_unknown_commit_exits_non_zero(git, base, name, expected):
    root = repo(git, base)
    sha = head_of(git, root, AGENT)

    assert git.run(root, "cherry", name, sha) == expected


@pytest.mark.parametrize(
    "state,expected",
    [
        pytest.param(
            land_by_rebase,
            observation(),
            id="a rebased branch has no merge commits beyond main",
        ),
        pytest.param(
            land_by_rebase_leaving_a_merge_only_edit,
            observation(stdout="<sha>\n"),
            id="a merge commit beyond main is listed",
        ),
    ],
)
def test_rev_list_merges_beyond_main_lists_only_merge_commits(
    git, base, state, expected
):
    root = repo(git, base)
    state(git, root)

    assert (
        git.run(root, "rev-list", "--merges", "main.." + head_of(git, root, AGENT))
        == expected
    )


def test_log_of_the_merge_commits_beyond_main_lists_their_subjects(git, base):
    root = repo(git, base)
    land_by_rebase_leaving_a_merge_only_edit(git, root)

    assert git.run(
        root, "log", "--merges", "--format=%s", "main.." + head_of(git, root, AGENT)
    ) == observation(stdout="Merge fix-x\n")
