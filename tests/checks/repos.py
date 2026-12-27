"""Building git repositories for bs-fmt's tests, in the current directory."""

import shutil
import subprocess
from pathlib import Path

MESSY = "messy\n"
TIDY = "tidy\n"


def tidy(text):
    """The fake markdown formatter: "messy" to "tidy", CRLF to LF."""
    return text.replace("\r\n", "\n").replace("messy", "tidy")


def git(*args):
    done = subprocess.run(
        ["git", *args], capture_output=True, text=True, check=True
    )
    return done.stdout


def init(branch):
    git("init", "-q", "-b", branch)
    git("config", "user.name", "Test")
    git("config", "user.email", "test@example.com")
    git("config", "commit.gpgsign", "false")


def write(name, text):
    path = Path(name)
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_bytes(text.encode())


def replace_with_link(directory, target):
    """Put a symlink to target where directory is, and remove its files."""
    shutil.rmtree(directory)
    Path(directory).symlink_to(target)


def commit(**files):
    """Write and commit files, each given as stem="text" for stem.md.

    Whatever else is in the working tree is committed with them.
    """
    for stem, text in files.items():
        write(f"{stem}.md", text)
    git("add", "-A")
    git("commit", "-q", "--allow-empty", "-m", "change")
