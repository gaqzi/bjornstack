"""Running a project's own formatters from script/fmt.d/."""

import os
import subprocess
import sys

from bs_checks.files import is_plain_file
from bs_checks.selection import formatter_files

DIRECTORY = "script/fmt.d"


def formatter_names(root):
    """Return the names of the executable files in root's script/fmt.d/, sorted.

    Without the directory there are none.
    """
    directory = root / DIRECTORY
    if not directory.is_dir():
        return []
    return sorted(
        path.name
        for path in directory.iterdir()
        if path.is_file() and os.access(path, os.X_OK)
    )


def run_formatter(root, name, paths, check):
    """Run the formatter called name on its files and say whether it passed.

    paths are the files the run takes, relative to root. Those that
    is_plain_file says no to when the formatter is to be run are left out.
    One that starts with "-" is given after "./", so that it is not read as an
    option. With check the formatter is told to write nothing. It fails when a
    call to it cannot be started or exits with anything but 0.
    """
    command = root / DIRECTORY / name
    asked = _call(root, [command, "file-types"], stdout=subprocess.PIPE)
    if asked is None or asked.returncode != 0:
        return False
    present = [path for path in paths if is_plain_file(root, path)]
    files = formatter_files(asked.stdout.decode(errors="replace"), present)
    if files is None:
        return True
    options = ["--check"] if check else []
    arguments = [f"./{f}" if f.startswith("-") else f for f in files]
    done = _call(root, [command, "fmt", *options, *arguments])
    return done is not None and done.returncode == 0


def _call(root, command, stdout=None):
    """Run command in root and return how it went, or None if not started.

    What it prints goes to this process's stderr, and to its stdout unless
    stdout says otherwise. Why it could not be started is printed to stderr.
    """
    # What Python still holds has to come out before what the command prints.
    sys.stdout.flush()
    sys.stderr.flush()
    try:
        return subprocess.run(command, cwd=root, stdout=stdout, check=False)
    except OSError as err:
        print(err.strerror, file=sys.stderr)
        return None
