"""What a test reads back from a repo around an installer run."""

import json
import os
import stat
import subprocess
from dataclasses import dataclass, replace

from project_setup import a
from project_setup.a.release_chain import (
    CLOSE_MARKER,
    CURRENT_CLOSE_MARKER,
    CURRENT_OPEN_MARKER,
    NAMES,
    OPEN_MARKER,
    files_of,
)
from project_setup.a.repo import MANAGED_FILES


def text_of(path):
    """The file's text, None when it is not a regular file (absent, a directory, a FIFO)."""
    return path.read_text() if path.is_file() else None


def mode_of(path):
    return stat.filemode(os.stat(path).st_mode)


def migrated(root):
    """The migrations that ran, one name per line; None when none ran."""
    return text_of(root / ".beads" / "migrated")


def areas_path(root):
    """Where the repo's areas file is: under .bjornstack/, else where an older release keeps it."""
    new = root / ".bjornstack" / "project-areas.json"
    return new if new.exists() else root / ".beads" / "workflow-project-areas.json"


def stamp_path(root):
    """Where the repo's stamp is: under .bjornstack/, else where an older release keeps it."""
    new = root / ".bjornstack" / "project-setup.json"
    return new if new.exists() else root / ".beads" / "workflow-project-setup.json"


def stamp_release(root):
    return stamp_json(root)["release"]


def lines_equal(text, line):
    return (text or "").splitlines().count(line)


def lines_holding(text, needle):
    return sum(1 for line in (text or "").splitlines() if needle in line)


def block_between_markers(text):
    """The lines between the install's marker lines of either spelling, markers left out."""
    lines = (text or "").splitlines(keepends=True)
    for open_marker, close_marker in (
        (CURRENT_OPEN_MARKER, CURRENT_CLOSE_MARKER),
        (OPEN_MARKER, CLOSE_MARKER),
    ):
        if open_marker + "\n" not in lines:
            continue
        after_open = lines[lines.index(open_marker + "\n") + 1 :]
        if close_marker + "\n" in after_open:
            return "".join(after_open[: after_open.index(close_marker + "\n")])
    return ""


def refusal_keys(output, heading):
    """The sorted keys an install named under the refusal line `heading`; () when it printed none."""
    lines = output.splitlines()
    named = lines[lines.index(heading) + 1 :] if heading in lines else []
    return tuple(sorted(line.strip() for line in named if line.strip()))


def temp_files(root):
    return len(list(root.glob(".CLAUDE.md.*")))


def area_keys(root):
    """The area names in the repo's areas file, in file order."""
    areas = json.loads(areas_path(root).read_text())
    return tuple(areas["areas"])


def managed_snapshot(root):
    """(files, entries): files maps each managed file to its (mtime_ns, inode), None where absent; entries are the names in TMPDIR (the repo's parent) other than the repo itself."""

    def identity(path):
        return (path.stat().st_mtime_ns, path.stat().st_ino) if path.exists() else None

    return (
        {relative: identity(root / relative) for relative in MANAGED_FILES},
        frozenset(p.name for p in root.parent.iterdir() if p.name != root.name),
    )


def snapshot_drift(before, after):
    """(rewritten, new_tmp_entries): the managed files whose mtime_ns or inode differ, and the TMPDIR entries that appeared, each sorted."""
    files_before, entries_before = before
    files_after, entries_after = after
    return (
        tuple(
            sorted(
                path for path in files_before if files_before[path] != files_after[path]
            )
        ),
        tuple(sorted(entries_after - entries_before)),
    )


def tree_snapshot(root):
    """Every path under the repo and every entry beside it, relative to the repo's parent, mapped to what a rewrite or a new mode would change: (mtime_ns, inode) for a file, the mode for a directory."""

    def identity(path):
        info = path.lstat()
        if stat.S_ISDIR(info.st_mode):
            return stat.filemode(info.st_mode)
        return (info.st_mtime_ns, info.st_ino)

    paths = [*root.parent.iterdir(), *root.rglob("*")]
    return {str(p.relative_to(root.parent)): identity(p) for p in paths}


def tree_drift(before, after):
    """The paths added, removed or changed between two tree snapshots, sorted."""
    return tuple(
        sorted(
            path
            for path in before.keys() | after.keys()
            if before.get(path) != after.get(path)
        )
    )


def git_status(root):
    """`git status --porcelain` of the repo: the empty string when the tree is clean."""
    return subprocess.run(
        ["git", "status", "--porcelain"],
        cwd=root,
        check=True,
        capture_output=True,
        text=True,
    ).stdout


@dataclass(frozen=True)
class SettingsState:
    """kind is "file", "fifo" or "absent"; text is the file's text, None unless kind is "file"."""

    kind: str
    text: object


def settings_state(root):
    path = root / ".claude" / "settings.json"
    if path.is_fifo():
        return SettingsState("fifo", None)
    if path.is_file():
        return SettingsState("file", path.read_text())
    return SettingsState("absent", None)


@dataclass(frozen=True)
class WrittenState:
    """Everything an install may write; text is None, and a flag False, where nothing is."""

    script_context: bool
    areas_file: bool
    stamp_file: bool
    prime_md: object
    claude_md: object


def written_state(root):
    return WrittenState(
        # os.path.exists, because Path.exists raises inside a directory this user cannot search
        script_context=os.path.exists(root / "script" / "context"),
        areas_file=areas_path(root).exists(),
        stamp_file=stamp_path(root).exists(),
        prime_md=text_of(root / ".beads" / "PRIME.md"),
        claude_md=text_of(root / "CLAUDE.md"),
    )


def nothing_written(**overrides):
    """A fresh bd init repo after an install that wrote nothing."""
    return replace(
        WrittenState(
            script_context=False,
            areas_file=False,
            stamp_file=False,
            prime_md=None,
            claude_md=a.bd_init_claude_md(),
        ),
        **overrides,
    )


def release_whose(root, relative, body_of):
    held = (root / relative).read_text()
    return next((name for name in NAMES if body_of(name) == held), None)


def release_whose_block(root, relative, body_of):
    held = block_between_markers((root / relative).read_text())
    return next((name for name in NAMES if body_of(name) == held), None)


def release_whose_files_the_stamp_holds(root):
    held = stamp_json(root)["files"]
    return next((name for name in NAMES if files_of(name) == held), None)


def stamp_json(root):
    return json.loads(stamp_path(root).read_text())
