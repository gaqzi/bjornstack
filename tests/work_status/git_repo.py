"""Run git in a test repository, under a fixed committer identity, and read a
record written there.
"""

import subprocess


def git(cwd, *args):
    """Run git in `cwd` and return its output without the trailing newline."""
    return subprocess.run(
        ["git", "-c", "user.name=t", "-c", "user.email=t@example.com", *args],
        cwd=str(cwd),
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()


def fields_of(path):
    """Return the record at `path` as field to value; a repeated field keeps its last value."""
    return dict(line.split(": ", 1) for line in path.read_text().splitlines())
