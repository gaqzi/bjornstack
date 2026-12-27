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


def formatter(name, types="*", on_types="", on_fmt="", executable=True):
    """Write script/fmt.d/<name>; call with the repository's root as cwd.

    on_types and on_fmt are shell lines run at the end of the file-types
    call and of any other call. Each call is recorded beside the repository.
    """
    logs = Path.cwd().parent
    path = Path("script/fmt.d") / name
    write(
        path,
        f"""#!/usr/bin/env sh
if [ "$1" = file-types ]; then
  echo '{name}' >> '{logs}/asked'
  printf '%s\\n' '{types}'
  {on_types}
else
  printf '%s|' '{name}' "$@" >> '{logs}/calls'
  echo >> '{logs}/calls'
  {on_fmt}
fi
""",
    )
    path.chmod(0o755 if executable else 0o644)


def commit(**files):
    """Write and commit files, each given as stem="text" for stem.md.

    Whatever else is in the working tree is committed with them.
    """
    for stem, text in files.items():
        write(f"{stem}.md", text)
    git("add", "-A")
    git("commit", "-q", "--allow-empty", "-m", "change")
