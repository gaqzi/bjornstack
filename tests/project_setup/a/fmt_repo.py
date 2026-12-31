"""A repo as the formatter release's script/fmt sees it, plus the files under test.

It holds that release's script/fmt. `with_release_markdown` adds the
release's script/fmt.d/markdown, and `with_fake_formatter` a formatter
that only records its call.
"""

import os
import stat
import subprocess

from project_setup.scripts import formatter_release_dir

# every fake formatter appends `<name> <args>` here, next to the repo, not in it
FMT_CALLS = "fmt-calls"
FMT_D = "script/fmt.d"
# the text a file held at the commit before an unstaged change
BEFORE = "old\n"


def fake_formatter(name, types, exit_code, calls):
    return f"""#!/bin/sh
[ "$1" = file-types ] && {{ echo "{types}"; exit 0; }}
echo "{name} $*" >> "{calls}"
exit {exit_code}
"""


class FmtRepoBuilder:
    def __init__(self):
        self._files = {}
        self._state = {}
        self._deleted = {}
        self._release_markdown = False
        self._fakes = {}
        self._links = {}

    def _put(self, path, text, state):
        self._files[path] = text
        self._state[path] = state
        return self

    def with_tracked(self, path, text):
        """Committed and unchanged."""
        return self._put(path, text, "tracked")

    def with_staged(self, path, text):
        return self._put(path, text, "staged")

    def with_unstaged(self, path, text):
        """Committed with other text, then changed on disk and not staged."""
        return self._put(path, text, "unstaged")

    def with_tracked_symlink(self, path, target):
        """Committed as a symbolic link to `target`, which is not part of the repo."""
        self._links[path] = target
        return self

    def with_ignored(self, path, text):
        return self._put(path, text, "ignored")

    def with_deleted(self, path):
        """Committed, then removed from disk."""
        self._deleted[path] = BEFORE
        return self

    def with_release_markdown(self):
        self._release_markdown = True
        return self

    def with_fake_formatter(self, name, types, *, exits=0):
        self._fakes[name] = (types, exits)
        return self

    def with_file(self, path, text):
        """Untracked, so a change as far as git is concerned."""
        return self._put(path, text, "untracked")

    def build(self, root):
        (root / "script").mkdir(parents=True)
        release = formatter_release_dir() / "files" / "script"
        self._copy(release / "fmt", root / "script" / "fmt")
        if self._release_markdown:
            self._copy(release / "fmt.d" / "markdown", root / FMT_D / "markdown")
        calls = root.parent / FMT_CALLS
        for name, (types, exits) in self._fakes.items():
            (root / FMT_D).mkdir(parents=True, exist_ok=True)
            (root / FMT_D / name).write_text(fake_formatter(name, types, exits, calls))
            (root / FMT_D / name).chmod(0o755)
        self._init_git(root)

    def _copy(self, source, target):
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_bytes(source.read_bytes())
        target.chmod(source.stat().st_mode | stat.S_IXUSR)

    def _write(self, root, path, text):
        (root / path).parent.mkdir(parents=True, exist_ok=True)
        (root / path).write_text(text)

    def _init_git(self, root):
        """A real repo whose HEAD holds the tracked, unstaged and deleted files."""

        def git(*args):
            env = {**os.environ, "GIT_CONFIG_GLOBAL": "/dev/null"}
            env["GIT_CONFIG_SYSTEM"] = "/dev/null"
            subprocess.run(
                ["git", *args], cwd=root, env=env, check=True, capture_output=True
            )

        git("init", "--quiet")
        git("config", "user.name", "Test")
        git("config", "user.email", "test@example.com")
        git("config", "commit.gpgsign", "false")
        ignored = [p for p, state in self._state.items() if state == "ignored"]
        (root / ".gitignore").write_text("".join(f"{p}\n" for p in ignored))
        committed = {".gitignore": None}
        for path, state in self._state.items():
            if state in ("tracked", "unstaged"):
                committed[path] = self._files[path] if state == "tracked" else BEFORE
        committed.update({path: text for path, text in self._deleted.items()})
        for path, text in committed.items():
            if text is not None:
                self._write(root, path, text)
            git("add", path)
        for path, target in self._links.items():
            (root / path).symlink_to(target)
            git("add", path)
        git("commit", "--quiet", "--allow-empty", "-m", "base")
        for path in self._deleted:
            (root / path).unlink()
        for path, text in self._files.items():
            self._write(root, path, text)
            if self._state[path] == "staged":
                git("add", path)

    def files(self):
        return dict(self._files)


def fmt_repo():
    return FmtRepoBuilder()
