"""The files and the git of the project whose suites are run."""

import os
import subprocess
import tempfile
from datetime import UTC, datetime
from pathlib import Path

FMT = "script/fmt"
SUITES = "script/test.d"
LOGS = "tmp/test"
LIMITS = ".bjornstack/test-limits.toml"


class GitError(Exception):
    """A git command failed; the message holds the command and git's words."""


def find_suites(root):
    """Return the names of root's suites, in order, and the mistakes.

    A mistake is what keeps a run from starting: no script/fmt to run, no
    suite, or a suite that is not executable.
    """
    mistakes = []
    fmt = root / FMT
    if not (fmt.is_file() and os.access(fmt, os.X_OK)):
        mistakes.append(f'File "{FMT}" does not exist or is not executable.')
    try:
        names = sorted(
            entry.name
            for entry in (root / SUITES).iterdir()
            if not entry.name.startswith(".") and not entry.is_dir()
        )
    except (FileNotFoundError, NotADirectoryError):
        names = []
    except OSError as err:
        mistakes.append(f'File "{SUITES}" cannot be read: {err.strerror}.')
        return [], mistakes
    if not names:
        mistakes.append(f'File "{SUITES}" holds no suite.')
    mistakes += [
        f'File "{SUITES}/{name}" is not executable.'
        for name in names
        if not os.access(root / SUITES / name, os.X_OK)
    ]
    return names, mistakes


def limits_content(root):
    """Return the bytes of root's limits file, empty when there is none.

    Raises OSError when there is one that cannot be read.
    """
    try:
        return (root / LIMITS).read_bytes()
    except FileNotFoundError:
        return b""


def chosen_suites(asked, names):
    """Return the suites to run and the names in asked that are no suite.

    The suites are those of names that are in asked, each once and in the order
    of names, or all of them when asked is empty. The unknown names keep the
    order of asked.
    """
    chosen = [name for name in names if not asked or name in asked]
    unknown = [name for name in asked if name not in names]
    return chosen, unknown


def without_git_location(environ):
    """Return environ without the variables that point git at a repository.

    Raises GitError.
    """
    location = set(_git(environ, "rev-parse", "--local-env-vars").split())
    return {
        name: value for name, value in environ.items() if name not in location
    }


def project_files(root, env):
    """Return the paths, from root, of the files of the project at root.

    They are the ones git tracks and the new ones it does not ignore. env is
    what git gets. Raises GitError.
    """
    listed = _git(
        env,
        "ls-files",
        "-z",
        "--cached",
        "--others",
        "--exclude-standard",
        cwd=root,
    )
    return tuple(path for path in listed.split("\0") if path)


def _git(env, *args, cwd=None):
    """Run git and return its stdout. Raises GitError."""
    command = ["git", *args]
    try:
        done = subprocess.run(
            command, cwd=cwd, env=env, capture_output=True, check=False
        )
    except OSError as err:
        raise GitError(f"{' '.join(command)}: {err}") from err
    if done.returncode != 0:
        said = os.fsdecode(done.stderr).strip()
        raise GitError(
            f"{' '.join(command)}: exit status {done.returncode}: {said}"
        )
    return os.fsdecode(done.stdout)


def make_log():
    """Make an empty log in tmp/test/, which git ignores, and return its path.

    The path is from the working directory. Raises OSError.
    """
    folder = Path(LOGS)
    folder.mkdir(parents=True, exist_ok=True)
    (folder / ".gitignore").write_text("*\n")
    started = datetime.now(UTC).strftime("%Y%m%dT%H%M%SZ")
    made, path = tempfile.mkstemp(
        prefix=f"{started}.", suffix=".log", dir=folder
    )
    os.close(made)
    return f"{LOGS}/{Path(path).name}"


def report_files(folder):
    """Return (name, bytes) for each .xml file in folder, in name order.

    The bytes are None for a file that cannot be read.
    """
    return [
        (path.name, _content(path))
        for path in sorted(Path(folder).glob("*.xml"))
    ]


def _content(path):
    try:
        return path.read_bytes()
    except OSError:
        # The suite's line names the file as one that cannot be read.
        return None
