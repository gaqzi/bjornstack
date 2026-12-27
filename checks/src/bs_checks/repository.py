"""Reading what has changed in the working directory's repository."""

import os
import subprocess
from pathlib import Path

from bs_checks.selection import Changes, Comparison


class GitError(Exception):
    """A git command failed; the message holds the command and git's words."""


def read_changes():
    """Return the repository's root and its Changes.

    Changed paths are compared with the commit where the branch left main,
    or with HEAD when there is no such commit. Raises GitError.
    """
    root = Path(_git(Path.cwd(), "rev-parse", "--show-toplevel")[:-1])
    tracked = _paths(root, "ls-files")
    untracked = _paths(root, "ls-files", "--others", "--exclude-standard")
    if not _commit_exists(root, "HEAD"):
        # Before the first commit everything tracked is an uncommitted change.
        return root, Changes(tracked, untracked, tracked)
    base = _where_branch_left_main(root) or "HEAD"
    changed = _paths(root, "diff", "--name-only", base, "--")
    return root, Changes(changed, untracked, tracked)


def read_comparison(root):
    """Return the Comparison of root's working tree as it is now.

    Raises GitError.
    """
    tracked = _paths(root, "ls-files")
    untracked = _paths(root, "ls-files", "--others", "--exclude-standard")
    base = None
    if _commit_exists(root, "HEAD"):
        base = _where_branch_left_main(root)
    if base is None:
        return Comparison(None, (), {}, frozenset(), untracked, tracked)
    changed, renamed = _changed_since(root, base)
    on_base = frozenset(_paths(root, "ls-tree", "-r", "--name-only", base))
    return Comparison(base, changed, renamed, on_base, untracked, tracked)


def read_committed(root, commit, path):
    """Return the bytes of the file at path in commit. Raises GitError."""
    return _git_bytes(root, "cat-file", "blob", f"{commit}:{path}")


def _changed_since(root, base):
    """Return the tracked paths that differ from base, and the renames.

    The renames map each new path to its old one.
    """
    # The flag keeps a user's diff.renames from changing what is a rename.
    fields = iter(
        _paths(root, "diff", "--name-status", "--find-renames", base, "--")
    )
    changed, renamed = [], {}
    for status in fields:
        path = next(fields)
        if status.startswith("R"):
            old, path = path, next(fields)
            renamed[path] = old
        changed.append(path)
    return tuple(changed), renamed


def _where_branch_left_main(root):
    """Return the commit HEAD shares with main, or None when there is none.

    Main is the local main, or origin/main when there is no local one.
    """
    for main in ("refs/heads/main", "refs/remotes/origin/main"):
        if _commit_exists(root, main):
            shared = _git(root, "merge-base", "HEAD", main, none_status=1)
            return None if shared is None else shared.strip()
    return None


def _commit_exists(root, name):
    found = _git(root, "rev-parse", "--verify", "--quiet", name, none_status=1)
    return found is not None


def _paths(root, command, *args):
    """Return the paths a git command lists, unquoted."""
    listed = _git(root, command, "-z", *args)
    return tuple(path for path in listed.split("\0") if path)


def _git(directory, *args, none_status=None):
    """Run git as _git_bytes does, and return its stdout as a str."""
    said = _git_bytes(directory, *args, none_status=none_status)
    return None if said is None else os.fsdecode(said)


def _git_bytes(directory, *args, none_status=None):
    """Run git in directory and return its stdout.

    Returns None when git exits with none_status, its way of saying there is
    nothing to answer with. Raises GitError on any other failure.
    """
    command = ["git", *args]
    try:
        done = subprocess.run(
            command, cwd=directory, capture_output=True, check=False
        )
    except OSError as err:
        raise GitError(f"{' '.join(command)}: {err}") from err
    if done.returncode == none_status:
        return None
    if done.returncode != 0:
        said = os.fsdecode(done.stderr).strip()
        raise GitError(
            f"{' '.join(command)}: exit status {done.returncode}: {said}"
        )
    return done.stdout
