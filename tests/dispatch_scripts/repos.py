"""The probe repo and the states the rebase script meets it in, built through a git driver."""

from dataclasses import dataclass, replace
from pathlib import Path

SEQUENCE_EDITOR = {"GIT_SEQUENCE_EDITOR": ":"}
FAIL_WHERE_B_EXISTS = "test ! -e b.txt"


def commit_file(git, root, name, text, subject):
    (root / name).write_text(text)
    git.must(root, "add", name)
    git.must(root, "commit", "-q", "-m", subject)


def probe_repo(git, base, *, probe_b_file="b.txt"):
    """main holds "base" and "base lib"; S holds "probe a" then "probe b" on top, and is checked out."""
    root = base / "repo"
    root.mkdir()
    git.must(root, "init", "-q", "-b", "main")
    commit_file(git, root, "a.txt", "line\n", "base")
    commit_file(git, root, "lib.txt", "old\n", "base lib")
    git.must(root, "checkout", "-q", "-b", "S")
    commit_file(git, root, "a.txt", "line changed by a\n", "probe a")
    commit_file(git, root, probe_b_file, "b\n", "probe b")
    return root


def conflicting_base(git, root):
    git.must(root, "checkout", "-q", "main")
    git.must(root, "checkout", "-q", "-b", "B2")
    commit_file(git, root, "a.txt", "line changed by B2\n", "B2")
    git.must(root, "checkout", "-q", "S")


def compatible_base(git, root):
    git.must(root, "checkout", "-q", "main")
    git.must(root, "checkout", "-q", "-b", "B2")
    commit_file(git, root, "other.txt", "other\n", "B2")
    git.must(root, "checkout", "-q", "S")


def moved_base(git, root):
    git.must(root, "checkout", "-q", "main")
    commit_file(git, root, "other.txt", "other\n", "moved")
    git.must(root, "checkout", "-q", "S")


def stopping_hook(git, root):
    hook = root / ".git" / "hooks" / "prepare-commit-msg"
    hook.write_text('#!/bin/sh\n! grep -q "probe b" "$1"\n')
    hook.chmod(0o755)


def compatible_base_with_stopping_hook(git, root):
    """A base B2 that does not conflict, plus a hook that fails the pick of "probe b".

    An empty commit does not stop `git rebase --exec`, and a hook fires only when
    a pick creates a commit. On the unmoved base the picks are fast-forwards that
    create nothing, so the hook never runs; B2 makes the picks real commits.
    Checked on git 2.53. The fake's fast-forward branch in `_pick` rests on the same fact.
    """
    compatible_base(git, root)
    stopping_hook(git, root)


def dirty_tracked_file(git, root):
    (root / "lib.txt").write_text("edited\n")


def untracked_file(git, root):
    (root / "scratch.txt").write_text("untracked\n")


def detached_at_probe_b(git, root):
    git.must(root, "checkout", "-q", "--detach", "S")


def reset_to_base(git, root):
    git.must(root, "reset", "-q", "--hard", "main")


def unrelated_history(git, root):
    git.must(root, "checkout", "-q", "--orphan", "unrelated")
    git.must(root, "rm", "-q", "-rf", ".")
    commit_file(git, root, "x.txt", "x\n", "X")
    git.must(root, "checkout", "-q", "S")


def unchanged(git, root):
    pass


def rebase_started(git, root):
    """A rebase that stopped on its first exec, so the rebase state stays on disk."""
    git.run(root, "rebase", "--exec", "false", "main", env=SEQUENCE_EDITOR)


def exec_failed_on_probe_b(git, root):
    git.run(root, *rebase("main", FAIL_WHERE_B_EXISTS), env=SEQUENCE_EDITOR)


def conflicted_on_probe_a(git, root):
    conflicting_base(git, root)
    git.run(root, *rebase("B2", "true"), env=SEQUENCE_EDITOR)


def stopped_by_hook(git, root):
    compatible_base_with_stopping_hook(git, root)
    git.run(root, *rebase("B2", "true"), env=SEQUENCE_EDITOR)


def linked_worktree(git, base):
    """The same repo, with S checked out in a linked worktree (.git is a file)."""
    root = probe_repo(git, base)
    git.must(root, "checkout", "-q", "main")
    linked = base / "linked"
    git.must(root, "worktree", "add", "-q", str(linked), "S")
    return linked


def working_tree(root):
    """Name to text of every file in the root, .git left out."""
    return {
        entry.name: entry.read_text()
        for entry in sorted(Path(root).iterdir())
        if entry.name != ".git"
    }


def rebase(onto, *execs):
    """The argv of the script's rebase call: each command as an --exec, then the passed line, then onto."""
    exec_args = [arg for command in execs for arg in ("--exec", command)]
    return ["rebase", *exec_args, "--exec", "git log -1 --format='passed %s'", onto]


@dataclass(frozen=True)
class Outcome:
    exit_code: int
    stdout: str
    stderr: str
    branch: str
    subjects: tuple
    status: str
    rebase_dir_exists: bool
    done: str


def outcome(**overrides):
    clean = Outcome(
        exit_code=0,
        stdout="passed probe a\npassed probe b\n",
        stderr="Successfully rebased and updated refs/heads/S.\n",
        branch="S",
        subjects=("base", "base lib", "probe a", "probe b"),
        status="",
        rebase_dir_exists=False,
        done="",
    )
    return replace(clean, **overrides)


def observed_after(git, root, *argv):
    """Run a git call with the editor disabled, then read the state it left behind."""
    result = git.run(root, *argv, env=SEQUENCE_EDITOR)
    rebase_dir = root / git.must(root, "rev-parse", "--git-path", "rebase-merge")
    done_file = rebase_dir / "done"
    return Outcome(
        exit_code=result.exit_code,
        stdout=result.stdout,
        stderr=result.stderr,
        branch=git.must(root, "rev-parse", "--abbrev-ref", "HEAD"),
        subjects=tuple(git.must(root, "log", "--format=%s", "--reverse").split("\n")),
        status=git.run(root, "status", "--porcelain", "--untracked-files=no").stdout,
        rebase_dir_exists=rebase_dir.exists(),
        done=git.normalise(done_file.read_text()) if done_file.exists() else "",
    )


@dataclass(frozen=True)
class Feature:
    root: Path
    worktree: Path
    m2: str
    head: str


def feature_repo(
    git,
    base,
    *,
    readme="line\n",
    first=("one.txt", "1\n", "add one"),
    second=("two.txt", "2\n", "add two"),
    m2_file=("other.txt", "other\n"),
):
    """main at M2 in base/repo; worktree base/feature on F at H, two commits on M, an ancestor of M2.

    M holds README. F's commits are `first` and `second` (file, text, subject);
    M2 is one more commit on main writing `m2_file`.
    """
    root = base / "repo"
    root.mkdir()
    git.must(root, "init", "-q", "-b", "main")
    commit_file(git, root, "README", readme, "M")
    worktree = base / "feature"
    git.must(root, "worktree", "add", "-q", "-b", "F", str(worktree), "main")
    commit_file(git, worktree, *first)
    commit_file(git, worktree, *second)
    commit_file(git, root, *m2_file, "M2")
    return Feature(
        root=root,
        worktree=worktree,
        m2=git.must(root, "rev-parse", "main"),
        head=git.must(worktree, "rev-parse", "F"),
    )


def subdir_feature(
    git,
    base,
    *,
    readme="line\n",
    first=("one.txt", "1\n", "add one"),
    second=("two.txt", "2\n", "add two"),
    m2_file=("other.txt", "other\n"),
):
    """feature_repo with a directory d in M, so a run can start in base/feature/d."""
    root = base / "repo"
    root.mkdir()
    git.must(root, "init", "-q", "-b", "main")
    (root / "d").mkdir()
    (root / "d" / "keep.txt").write_text("keep\n")
    git.must(root, "add", "d/keep.txt")
    commit_file(git, root, "README", readme, "M")
    worktree = base / "feature"
    git.must(root, "worktree", "add", "-q", "-b", "F", str(worktree), "main")
    commit_file(git, worktree, *first)
    (worktree / "d").mkdir(exist_ok=True)
    (worktree / second[0]).parent.mkdir(exist_ok=True)
    commit_file(git, worktree, *second)
    commit_file(git, root, *m2_file, "M2")
    return Feature(
        root=root,
        worktree=worktree,
        m2=git.must(root, "rev-parse", "main"),
        head=git.must(worktree, "rev-parse", "F"),
    )


@dataclass(frozen=True)
class FixupFeature:
    root: Path
    worktree: Path
    base: str
    head: str


PARSER_FIXUP = ("parser.txt", "parser fixed\n", "fixup! add parser")


def feature_with_fixups(
    git,
    base,
    *,
    lexer=("lexer.txt", "lexer\n", "add lexer"),
    fixups=(PARSER_FIXUP,),
    main_moved=False,
):
    """main at M in base/repo; worktree base/feature on F at H: "add parser", `lexer`, then each of `fixups`, on M.

    M holds README. `lexer` and every fixup are (file, text, subject); with
    `main_moved` main gets one more commit after F branched off, so main is no
    ancestor of F.
    """
    root = base / "repo"
    root.mkdir()
    git.must(root, "init", "-q", "-b", "main")
    commit_file(git, root, "README", "M\n", "M")
    m = git.must(root, "rev-parse", "main")
    worktree = base / "feature"
    git.must(root, "worktree", "add", "-q", "-b", "F", str(worktree), "main")
    commit_file(git, worktree, "parser.txt", "parser\n", "add parser")
    commit_file(git, worktree, *lexer)
    for fixup in fixups:
        commit_file(git, worktree, *fixup)
    if main_moved:
        commit_file(git, root, "other.txt", "other\n", "M2")
    return FixupFeature(
        root=root,
        worktree=worktree,
        base=m,
        head=git.must(worktree, "rev-parse", "F"),
    )


@dataclass(frozen=True)
class SquashedFeature:
    root: Path
    worktree: Path
    m2: str
    tested_head: str
    head: str


def squashed_fixup_feature(git, base, *, lexer=None):
    """main at M2 in base/repo; worktree base/feature on F at H2: "add parser" with its fixup squashed in, on M.

    `tested_head` is H, F's head before the squash: "add parser", then (when
    `lexer` is a (file, text, subject)) the lexer commit, then "fixup! add parser".
    H is no longer a branch, only a commit the repository still holds.
    """
    root = base / "repo"
    root.mkdir()
    git.must(root, "init", "-q", "-b", "main")
    commit_file(git, root, "README", "M\n", "M")
    m = git.must(root, "rev-parse", "main")
    worktree = base / "feature"
    git.must(root, "worktree", "add", "-q", "-b", "F", str(worktree), "main")
    commit_file(git, worktree, "parser.txt", "parser\n", "add parser")
    if lexer:
        commit_file(git, worktree, *lexer)
    commit_file(git, worktree, *PARSER_FIXUP)
    tested_head = git.must(worktree, "rev-parse", "F")
    git.must(worktree, "rebase", "-q", "-i", "--autosquash", m, env=SEQUENCE_EDITOR)
    commit_file(git, root, "other.txt", "other\n", "M2")
    return SquashedFeature(
        root=root,
        worktree=worktree,
        m2=git.must(root, "rev-parse", "main"),
        tested_head=tested_head,
        head=git.must(worktree, "rev-parse", "F"),
    )


def hook(feature, name, body):
    path = feature.root / ".git" / "hooks" / name
    path.write_text("#!/bin/sh\n" + body)
    path.chmod(0o755)


def failing_commit_hook(git, feature):
    """Fails every commit a pick creates: the fixup's pick, as the earlier picks fast-forward."""
    hook(feature, "prepare-commit-msg", "exit 1\n")


def refusing_rebase_hook(git, feature):
    """Refuses the rebase before any commit is applied, so no commit is being applied when it stops."""
    hook(feature, "pre-rebase", "exit 1\n")


def slow_commit_hook(marker):
    """A commit hook that touches `marker`, then sleeps 5 seconds with its output detached from the caller's pipes."""

    def install(git, feature):
        hook(
            feature,
            "prepare-commit-msg",
            "touch %s\nsleep 5 >/dev/null 2>&1 </dev/null\n" % marker,
        )

    return install


def detached_feature(git, feature):
    git.must(feature.worktree, "checkout", "-q", "--detach")


def dirty_tracked_file_in_feature(git, feature):
    (feature.worktree / "README").write_text("edited\n")


def untracked_file_in_feature(git, feature):
    (feature.worktree / "scratch.txt").write_text("untracked\n")


def rebase_started_in_feature(git, feature):
    """A rebase stopped on its first exec: the rebase state stays on disk and HEAD is detached."""
    git.run(feature.worktree, "rebase", "--exec", "false", "main", env=SEQUENCE_EDITOR)


def feature_unchanged(git, feature):
    pass


@dataclass(frozen=True)
class Landing:
    root: Path
    m: str
    s1: str


def landing_repo(git, base):
    """Checkout base/repo on main (T) at M; branch story (S) is one commit, S1, ahead of M.

    M holds a.txt; S1 rewrites it.
    """
    root = base / "repo"
    root.mkdir()
    git.must(root, "init", "-q", "-b", "main")
    commit_file(git, root, "a.txt", "line\n", "M")
    m = git.must(root, "rev-parse", "main")
    git.must(root, "checkout", "-q", "-b", "story")
    commit_file(git, root, "a.txt", "line changed by S1\n", "S1")
    s1 = git.must(root, "rev-parse", "story")
    git.must(root, "checkout", "-q", "main")
    return Landing(root=root, m=m, s1=s1)


def target_moved(git, landing):
    """main gains M2, a commit story does not contain, so story has diverged."""
    commit_file(git, landing.root, "other.txt", "other\n", "M2")


def story_at_target(git, landing):
    git.must(landing.root, "branch", "-q", "-f", "story", "main")


def story_behind_target(git, landing):
    """main takes story's commit and one more, so story is an ancestor of main."""
    git.must(landing.root, "merge", "-q", "--ff-only", "story")
    commit_file(git, landing.root, "other.txt", "other\n", "M2")


def dirty_file_story_rewrites(git, landing):
    """An uncommitted change to a.txt, which the merge of story would overwrite."""
    (landing.root / "a.txt").write_text("edited\n")


def detached_checkout(git, landing):
    git.must(landing.root, "checkout", "-q", "--detach")


def landing_unchanged(git, landing):
    pass


@dataclass(frozen=True)
class Ranged:
    root: Path
    b: str
    f: str


def ranged_repo(git, base, *, change=None):
    """Checkout base/repo on main: B holds a.txt and b.txt; F is one commit on B that `change` makes.

    By default F rewrites a.txt and b.txt. `change` is called with (git, root)
    and leaves its edits in the tree; F commits them all, or is empty when it makes none.
    """
    root = base / "repo"
    root.mkdir()
    git.must(root, "init", "-q", "-b", "main")
    commit_file(git, root, "a.txt", "a\n", "B0")
    commit_file(git, root, "b.txt", "b\n", "B")
    b = git.must(root, "rev-parse", "main")
    (change or two_files_changed)(git, root)
    git.must(root, "add", "-A")
    git.must(root, "commit", "-q", "--allow-empty", "-m", "F")
    return Ranged(root=root, b=b, f=git.must(root, "rev-parse", "main"))


def two_files_changed(git, root):
    (root / "a.txt").write_text("a changed\n")
    (root / "b.txt").write_text("b changed\n")


def one_file_renamed(git, root):
    git.must(root, "mv", "a.txt", "renamed.txt")


def one_binary_file_added(git, root):
    (root / "blob.bin").write_bytes(b"\x00\x01\x02\xff\x00")


def nothing_changed(git, root):
    pass
