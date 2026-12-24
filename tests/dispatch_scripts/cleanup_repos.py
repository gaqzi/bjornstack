"""The agent-worktree repo and the states cleanup-landed meets it in, built through a git driver.

main holds "base"; branch worktree-agent-3fa9 is checked out in
.claude/worktrees/agent-3fa9 with "probe a" and "probe b" on top. The
builders take a git driver (the fake or real git) and the repo root. The
observer reads branch heads through the driver, and the registered worktrees,
directories and locks straight from git's admin files, because the script
reads those files itself and `git worktree list` fails on an unreadable lock.

The lock reason has the shape of a real Claude Code lock file
(.git/worktrees/<name>/locked), recorded from this repo's own agent
worktrees: "claude agent <agent id> (pid <n> start <date>)".
"""

import os
import re
import shutil
import subprocess
import sys
from dataclasses import dataclass, replace
from pathlib import Path

from dispatch_scripts.repos import commit_file

AGENT = "worktree-agent-3fa9"
WT = ".claude/worktrees/agent-3fa9"
FEAT_WT = ".claude/worktrees/feature-feat"
WT_7C21 = ".claude/worktrees/agent-7c21"
HOLDER_LOCK = (
    WT,
    "claude agent agent-3fa9 (pid N start Sat Nov 28 15:18:14 2026)",
)


@dataclass(frozen=True)
class Outcome:
    exit_code: int
    stdout: tuple
    stderr_found: tuple
    branches: tuple
    moved: tuple
    worktrees: tuple
    dirs: tuple
    locks: tuple
    stray_files: tuple


def outcome(**overrides):
    """The default: AGENT landed, so its worktree and branch are gone."""
    clean = Outcome(
        exit_code=0,
        stdout=("removed " + AGENT,),
        stderr_found=(),
        branches=("main",),
        moved=(),
        worktrees=(),
        dirs=(),
        locks=(),
        stray_files=(),
    )
    return replace(clean, **overrides)


def kept(**overrides):
    """Scenario: nothing was changed; AGENT, its worktree and dir remain."""
    unchanged = {
        "exit_code": 1,
        "stdout": (),
        "branches": ("main", AGENT),
        "worktrees": (WT,),
        "dirs": (WT,),
    }
    return outcome(**{**unchanged, **overrides})


def add_agent(git, root, agent_id, subjects):
    """Branch worktree-agent-<id> in .claude/worktrees/agent-<id>, with commits."""
    path = root / ".claude" / "worktrees" / ("agent-" + agent_id)
    git.must(
        root, "worktree", "add", "-q", "-b", "worktree-agent-" + agent_id, str(path)
    )
    for subject in subjects:
        commit_file(git, path, f"{agent_id}-{subject}.txt", subject, subject)
    return path


def repo(git, base):
    """main holds "base"; AGENT holds "probe a" and "probe b" in its worktree."""
    root = base / "repo"
    root.mkdir()
    git.must(root, "init", "-q", "-b", "main")
    commit_file(git, root, "base.txt", "base\n", "base")
    add_agent(git, root, "3fa9", ("probe a", "probe b"))
    return root


def worktree_of(root, agent_id="3fa9"):
    return root / ".claude" / "worktrees" / ("agent-" + agent_id)


def land_by_merge(git, root, branch=AGENT):
    git.must(root, "merge", "-q", "--no-edit", branch)


def land_by_rebase(git, root):
    commit_file(git, root, "moved.txt", "moved\n", "main moves on")
    git.must(root, "cherry-pick", AGENT + "~1", AGENT)


def land_by_rebase_then_edit(git, root):
    land_by_rebase(git, root)
    commit_file(
        git, root, "3fa9-probe a.txt", "probe a, edited\n", "main edits probe a"
    )


def land_probe_a_only_by_rebase(git, root):
    commit_file(git, root, "moved.txt", "moved\n", "main moves on")
    git.must(root, "cherry-pick", AGENT + "~1")


def branch_fix_x_off_main(git, root):
    git.must(root, "checkout", "-q", "-b", "fix-x")
    commit_file(git, root, "fix.txt", "fix\n", "fix x")
    git.must(root, "checkout", "-q", "main")


def merge_fix_x_into_agent(git, root):
    """AGENT merges fix-x; the merge commit "Merge fix-x" carries its own edit (merge.txt)."""
    agent = worktree_of(root)
    git.must(agent, "merge", "-q", "--no-commit", "fix-x")
    commit_file(git, agent, "merge.txt", "edited in the merge\n", "Merge fix-x")


def land_by_rebase_leaving_a_merge_only_edit(git, root):
    branch_fix_x_off_main(git, root)
    land_by_rebase(git, root)
    git.must(root, "cherry-pick", "fix-x")
    merge_fix_x_into_agent(git, root)


def land_by_rebase_then_merge_the_branch_with_its_merge_commit(git, root):
    land_by_rebase_leaving_a_merge_only_edit(git, root)
    land_by_merge(git, root)


def land_by_squash(git, root):
    commit_file(git, root, "moved.txt", "moved\n", "main moves on")
    git.must(root, "merge", "-q", "--squash", AGENT)
    git.must(root, "commit", "-q", "-m", "squash of probe a and probe b")


def lock_reason(pid):
    return f"claude agent agent-3fa9 (pid {pid} start Sat Nov 28 15:18:14 2026)"


def stopped_pid():
    child = subprocess.Popen([sys.executable, "-c", "pass"])
    child.wait()
    return child.pid


def lock_worktree(git, root, *reason):
    """The script's own form: the worktree's absolute path, after any --reason."""
    git.must(root, "worktree", "lock", *reason, str(worktree_of(root)))


def lock_with_stopped_holder(git, root):
    lock_worktree(git, root, "--reason", lock_reason(stopped_pid()))


def lock_with_live_holder(git, root):
    lock_worktree(git, root, "--reason", lock_reason(os.getpid()))


def lock_with_unnamed_holder(git, root):
    lock_worktree(git, root, "--reason", "held by a session")


def lock_naming_out_of_range_pid(git, root):
    lock_worktree(git, root, "--reason", lock_reason("9" * 23))


def lock_naming_pid_4242(git, root):
    lock_worktree(git, root, "--reason", lock_reason(4242))


def lock_without_reason(git, root):
    lock_worktree(git, root)


def unlock_worktree(git, root):
    git.must(root, "worktree", "unlock", str(worktree_of(root)))


def remove_worktree(git, root):
    git.must(root, "worktree", "remove", str(worktree_of(root)))


def lock_that_cannot_be_read(git, root):
    lock_without_reason(git, root)
    lock_file = root / ".git" / "worktrees" / "agent-3fa9" / "locked"
    lock_file.write_text("held by a session")
    lock_file.chmod(0)


def admin_directory_of(root, name="agent-3fa9"):
    return root / ".git" / "worktrees" / name


def read_only_admin_directory(git, root):
    """The worktree's admin directory can be read but not written. The test restores it."""
    admin_directory_of(root).chmod(0o555)


def read_only_worktrees_directory(git, root):
    """<common>/worktrees can be read but not written; each admin directory in it stays writable. The test restores it."""
    admin_directory_of(root).parent.chmod(0o555)


def unchanged(git, root):
    pass


def edit_probe_a_in_its_worktree(git, root):
    (worktree_of(root) / "3fa9-probe a.txt").write_text("changed\n")


def delete_worktree_directory(git, root):
    shutil.rmtree(worktree_of(root))


def feature_worktree(git, root):
    path = root / ".claude" / "worktrees" / "feature-feat"
    git.must(root, "worktree", "add", "-q", "-b", "feat", str(path))
    return path


def feature_worktree_subdirectory(git, root):
    path = feature_worktree(git, root) / "sub"
    path.mkdir()
    return path


def feature_with_agent_fast_forwarded(git, root):
    feature = feature_worktree(git, root)
    git.must(feature, "merge", "-q", "--ff-only", AGENT)
    return feature


def feature_with_agent_rebased(git, root):
    feature = feature_worktree(git, root)
    commit_file(git, feature, "feature.txt", "feature\n", "feature moves on")
    git.must(feature, "cherry-pick", AGENT + "~1", AGENT)
    return feature


def two_more_agents_one_merged_each(git, root):
    add_agent(git, root, "7c21", ("probe c",))
    add_agent(git, root, "9e04", ("probe d",))
    land_by_merge(git, root)
    land_by_merge(git, root, "worktree-agent-9e04")


def move_worktree_outside(git, root):
    git.must(
        root, "worktree", "move", str(worktree_of(root)), str(root.parent / "elsewhere")
    )


def agent_3fa9_with_gitdir_through_a_symlink(git, root):
    """AGENT's admin gitdir names its own worktree as <wt>/link/x, link being a symlink to <wt> and x one to ".".

    Git lists that string as written; the script's own path for it is the
    gitdir's directory, <wt>/link. Both resolve to the worktree, so git
    accepts either.
    """
    wt = worktree_of(root)
    (wt / "link").symlink_to(wt)
    (wt / "x").symlink_to(".")
    (admin_directory_of(root) / "gitdir").write_text(f"{wt}/link/x\n")


def agent_7c21_with_gitdir_of_agent_3fa9_pointing_at_it(git, root):
    """A second agent with its own work; AGENT's admin gitdir file now names that agent's directory."""
    add_agent(git, root, "7c21", ("probe c",))
    gitdir = root / ".git" / "worktrees" / "agent-3fa9" / "gitdir"
    gitdir.write_text(f"{worktree_of(root, '7c21')}/.git\n")


def agent_7c21_with_head_naming_the_branch_of_agent_3fa9(git, root):
    """A second agent whose admin HEAD names AGENT's branch, as `checkout --ignore-other-worktrees` leaves it."""
    add_agent(git, root, "7c21", ("probe c",))
    head = root / ".git" / "worktrees" / "agent-7c21" / "HEAD"
    head.write_text(f"ref: refs/heads/{AGENT}\n")


def forge_admin_of_agent_7c21(git, root, head, gitdir, lock):
    """Agent 7c21 rewrites only its own admin dir (HEAD, gitdir, locked) to name AGENT's branch and worktree.

    `gitdir` may hold {wt}, AGENT's worktree path.
    """
    add_agent(git, root, "7c21", ("probe c",))
    admin = admin_directory_of(root, "agent-7c21")
    (admin / "HEAD").write_text(head, encoding="utf-8")
    (admin / "gitdir").write_text(gitdir.format(wt=worktree_of(root)))
    (admin / "locked").write_text(lock)


def forged_by_agent_7c21(head, gitdir):
    """The forged admin dir of 7c21, locked with the reason of a holder that has stopped."""

    def forge(git, root):
        lock = f"claude agent agent-7c21 (pid {stopped_pid()})\n"
        forge_admin_of_agent_7c21(git, root, head, gitdir, lock)

    return forge


def forged_by_agent_7c21_with_plain_lock(head, gitdir):
    """The forged admin dir of 7c21, with a lock reason that is the same on every run."""

    def forge(git, root):
        forge_admin_of_agent_7c21(git, root, head, gitdir, "forged\n")

    return forge


def lock_of_agent_7c21_that_cannot_be_read(git, root):
    add_agent(git, root, "7c21", ("probe c",))
    lock_file = admin_directory_of(root, "agent-7c21") / "locked"
    lock_file.write_text("held by a session")
    lock_file.chmod(0)


def head_of_agent_3fa9_written_with_two_spaces(git, root):
    head = admin_directory_of(root) / "HEAD"
    head.write_text(f"ref:  refs/heads/{AGENT}\n")


def worktree_list(git, root):
    """(exit code, main checkout's stanza, the other stanzas in name order) of `worktree list --porcelain`."""
    done = git.run(root, "worktree", "list", "--porcelain")
    first, *rest = done.stdout.split("\n\n")
    return done.exit_code, first + "\n", tuple(sorted(s + "\n" for s in rest if s))


def main_checkout(git, root):
    return root


def head_of(git, root, branch):
    """The sha of a branch, asked the way the script asks."""
    return git.must(
        root, "rev-parse", "--verify", "--quiet", f"refs/heads/{branch}^{{commit}}"
    )


@dataclass(frozen=True)
class AdminFiles:
    """What <common dir>/worktrees/<name>/ holds that the script reads; None for a file that is not there."""

    exists: bool
    gitdir: str
    head: str
    locked: str


def admin_files(**overrides):
    """The default: the files `git worktree add -q -b worktree-agent-3fa9` leaves."""
    clean = AdminFiles(
        exists=True,
        gitdir="<tmp>/repo/.claude/worktrees/agent-3fa9/.git\n",
        head="ref: refs/heads/worktree-agent-3fa9\n",
        locked=None,
    )
    return replace(clean, **overrides)


def admin_files_of(git, root, name="agent-3fa9"):
    """The observer of admin_files: each file's exact text, tmp path normalised."""
    admin = root / ".git" / "worktrees" / name

    def text(file):
        try:
            return (
                git.normalise((admin / file).read_text())
                if (admin / file).exists()
                else None
            )
        except OSError:
            return "<unreadable>"

    return AdminFiles(
        exists=admin.is_dir(),
        gitdir=text("gitdir"),
        head=text("HEAD"),
        locked=text("locked"),
    )


def lock_reason_of(lock_file):
    """The lock's reason with its pid masked, so a literal can name it."""
    try:
        text = lock_file.read_text().strip()
    except OSError:
        return "<unreadable>"
    return re.sub(r"pid \d+", "pid N", text)


def snapshot(git, root):
    """Branch heads, and the registered worktrees, dirs and locks, as literals."""
    real = Path(os.path.realpath(root))
    heads = {}
    for line in git.must(
        root, "for-each-ref", "--format=%(refname:short) %(objectname)", "refs/heads"
    ).splitlines():
        name, sha = line.split(" ")
        heads[name] = sha
    worktrees, locks = [], []
    admin_root = real / ".git" / "worktrees"
    for admin in sorted(admin_root.iterdir()) if admin_root.exists() else []:
        if not admin.is_dir():
            continue  # a stray file, which written_directory_files reports
        if not (admin / "gitdir").exists():
            worktrees.append("<no gitdir in admin %s>" % admin.name)  # half removed
            continue
        gitdir = (admin / "gitdir").read_text().strip()
        path = os.path.relpath(os.path.realpath(os.path.dirname(gitdir)), real)
        worktrees.append(path)
        if (admin / "locked").exists():
            locks.append((path, lock_reason_of(admin / "locked")))
    base = real / ".claude" / "worktrees"
    dirs = [
        os.path.relpath(p, real)
        for p in (sorted(base.iterdir()) if base.exists() else [])
        if p.is_dir()
    ]
    return heads, tuple(sorted(worktrees)), tuple(sorted(dirs)), tuple(sorted(locks))


def written_directory_files(root):
    """Every file now in the directories the script writes, as paths relative to root."""
    real = Path(os.path.realpath(root))
    directories = [real / ".claude" / "worktrees", real / ".git" / "refs" / "heads"]
    admin_root = real / ".git" / "worktrees"
    if admin_root.exists():
        directories += [admin_root, *sorted(admin_root.iterdir())]
    return {
        os.path.relpath(f, real)
        for d in directories
        if d.is_dir()
        for f in d.iterdir()
        if f.is_file()
    }


def observed(before_heads, after, exit_code, captured, needles, stray_files=()):
    """The Outcome of a run, from the heads before it, the snapshot after and what it printed."""
    heads, worktrees, dirs, locks = after
    return Outcome(
        exit_code=exit_code,
        stdout=tuple(captured.out.splitlines()),
        stderr_found=tuple(n for n in needles if n in captured.err),
        branches=tuple(sorted(heads)),
        moved=tuple(
            sorted(n for n in heads if before_heads.get(n, heads[n]) != heads[n])
        ),
        worktrees=worktrees,
        dirs=dirs,
        locks=locks,
        stray_files=tuple(sorted(stray_files)),
    )
