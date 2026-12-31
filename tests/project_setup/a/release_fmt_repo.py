"""A git repo holding the formatter release's script/fmt and script/fmt.d/markdown, as an install leaves them.

Files are copied from the release's files/ directory when they exist, so a
release that lacks them shows up as missing behaviour, not as a harness
error. `with_fake_uvx` puts a `uvx` first on PATH that appends its argv, one
line per call, to a file beside the repo and exits 0: the third-party
boundary, nothing more. Without it the real uvx runs.
"""

import os
import stat
import subprocess

from project_setup.scripts import formatter_release_dir

UVX_CALLS = "uvx-calls"
PINNED = (
    "--exclude-newer 2026-12-15T00:00:00Z --from mdformat==0.7.22 --with mdformat-gfm==0.4.1 "
    "--with mdformat-frontmatter==2.0.10 mdformat --wrap 72 --number"
)


class ReleaseFmtRepoBuilder:
    def __init__(self, root):
        self.root = root
        self._tracked = {}
        self._fake_uvx = False

    def with_tracked(self, path, text):
        self._tracked[path] = text
        return self

    def with_fake_uvx(self):
        self._fake_uvx = True
        return self

    def build(self):
        files = formatter_release_dir() / "files" / "script"
        for source, target in (
            (files / "fmt", "script/fmt"),
            (files / "fmt.d" / "markdown", "script/fmt.d/markdown"),
        ):
            if source.is_file():
                (self.root / target).parent.mkdir(parents=True, exist_ok=True)
                (self.root / target).write_bytes(source.read_bytes())
                (self.root / target).chmod(0o755)
        for path, text in self._tracked.items():
            (self.root / path).parent.mkdir(parents=True, exist_ok=True)
            (self.root / path).write_text(text)
        self._git("init", "--quiet")
        self._git("add", "-A")
        self._git(
            "-c", "user.name=Test", "-c", "user.email=t@example.com",
            "-c", "commit.gpgsign=false", "commit", "--quiet", "-m", "base",
        )  # fmt: skip
        if self._fake_uvx:
            fake_bin = self.root.parent / "fake-bin"
            fake_bin.mkdir()
            (fake_bin / "uvx").write_text(
                f'#!/bin/sh\nprintf \'%s\\n\' "$*" >> "{self.calls_file}"\nexit 0\n'
            )
            (fake_bin / "uvx").chmod(stat.S_IRWXU)
        return self

    @property
    def calls_file(self):
        return self.root.parent / UVX_CALLS

    def calls(self):
        if not self.calls_file.exists():
            return ()
        return tuple(self.calls_file.read_text().splitlines())

    def run(self, *args, ci=False):
        env = {k: v for k, v in os.environ.items() if k != "CI"}
        if self._fake_uvx:
            env["PATH"] = f"{self.root.parent / 'fake-bin'}{os.pathsep}{env['PATH']}"
        if ci:
            env["CI"] = "true"
        return subprocess.run(
            ["sh", "script/fmt", *args],
            cwd=self.root,
            env=env,
            stdin=subprocess.DEVNULL,
            capture_output=True,
            text=True,
            check=False,
        )

    def text(self, path):
        return (self.root / path).read_text()

    def _git(self, *args):
        env = {**os.environ, "GIT_CONFIG_GLOBAL": "/dev/null"}
        env["GIT_CONFIG_SYSTEM"] = "/dev/null"
        subprocess.run(
            ["git", *args], cwd=self.root, env=env, check=True, capture_output=True
        )


def release_fmt_repo(root):
    return ReleaseFmtRepoBuilder(root)
