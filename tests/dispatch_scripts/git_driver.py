"""One interface over a fake git and a real git, so one case body runs against both.

A driver runs a git call in a root and returns what it did as an
Observation: exit code, stdout, stderr, with shas, the test's tmp dir and git's
progress chatter normalised away. Exact shas are never compared, and
neither is the rebase progress text ("Rebasing (2/6)", hints) that differs
between git versions; stderr keeps only the lines that say what went wrong
or that it worked.

The fake is `FakeGit` in dispatch_scripts/fake_git.py, with:
  run(argv, cwd, env) -> subprocess.CompletedProcess   (argv is after `git`)
  popen(argv, cwd, env) -> object with stdout (line iterator), wait(),
                           poll(), terminate()
"""

import os
import re
import signal
import subprocess
import time
from dataclasses import dataclass, replace

from dispatch_scripts.fake_git import FakeGit

ENV = {
    **os.environ,
    "GIT_CONFIG_GLOBAL": os.devnull,
    "GIT_CONFIG_SYSTEM": os.devnull,
    "GIT_AUTHOR_NAME": "t",
    "GIT_AUTHOR_EMAIL": "t@example.com",
    "GIT_COMMITTER_NAME": "t",
    "GIT_COMMITTER_EMAIL": "t@example.com",
    # No background `git maintenance run --auto`: its `git worktree prune`
    # races the listing of a state with two admin dirs for one path (bs-ydst).
    "GIT_CONFIG_COUNT": "1",
    "GIT_CONFIG_KEY_0": "maintenance.auto",
    "GIT_CONFIG_VALUE_0": "false",
}
SHA = re.compile(r"\b[0-9a-f]{7,40}\b")
KEPT_STDERR_LINE = re.compile(r"^(error|fatal|warning): |^Successfully ")


@dataclass(frozen=True)
class Observation:
    exit_code: int
    stdout: str
    stderr: str


@dataclass(frozen=True)
class Streamed:
    lines: tuple
    exit_code: int
    poll_after_wait: int
    poll_after_terminate: int


@dataclass(frozen=True)
class Terminated:
    lines: tuple
    exit_code: int


def terminated(**overrides):
    clean = Terminated(lines=(), exit_code=-15)
    return replace(clean, **overrides)


def observation(**overrides):
    clean = Observation(exit_code=0, stdout="", stderr="")
    return replace(clean, **overrides)


def streamed(**overrides):
    clean = Streamed(
        lines=("passed probe a\n", "passed probe b\n"),
        exit_code=0,
        poll_after_wait=0,
        poll_after_terminate=0,
    )
    return replace(clean, **overrides)


class Driver:
    def __init__(self, base):
        self.base = str(base)

    def normalise(self, text):
        return SHA.sub("<sha>", text.replace(self.base, "<tmp>"))

    def _kept(self, stderr):
        lines = [x for x in stderr.splitlines() if KEPT_STDERR_LINE.match(x)]
        return self.normalise("".join(x + "\n" for x in lines))

    def run(self, root, *argv, env=None):
        done = self._run(root, argv, {**ENV, **(env or {})})
        return Observation(
            exit_code=done.returncode,
            stdout=self.normalise(done.stdout),
            stderr=self._kept(done.stderr),
        )

    def must(self, root, *argv, env=None):
        """Run a call that has to succeed; return its raw stdout, stripped."""
        done = self._run(root, argv, {**ENV, **(env or {})})
        assert done.returncode == 0, (argv, done.stdout, done.stderr)
        return done.stdout.strip()

    def stream(self, root, *argv, env=None):
        proc = self._popen(root, argv, {**ENV, **(env or {})})
        lines = tuple(self.normalise(x) for x in proc.stdout)
        exit_code = proc.wait()
        polled = proc.poll()
        proc.terminate()
        return Streamed(
            lines=lines,
            exit_code=exit_code,
            poll_after_wait=polled,
            poll_after_terminate=proc.poll(),
        )

    def terminate_streamed(self, root, *argv, marker, read, env=None):
        """Stream a rebase, read `read` lines, wait until the blocked exec has written
        its pid to `marker`, terminate the process and wait for it.

        A killed git leaves its exec running, so the exec is killed here by its pid.
        """
        proc = self._popen(root, argv, {**ENV, **(env or {})})
        try:
            lines = tuple(self.normalise(next(proc.stdout)) for _ in range(read))
            deadline = time.time() + 15
            while not (marker.exists() and marker.read_text().strip()):
                assert time.time() < deadline, "the exec never started"
                time.sleep(0.01)
            proc.terminate()
            return Terminated(lines=lines, exit_code=proc.wait())
        finally:
            try:
                os.kill(int(marker.read_text()), signal.SIGKILL)
            except (OSError, ValueError):
                pass


class RealGit(Driver):
    def _run(self, root, argv, env):
        return subprocess.run(
            ["git", *argv],
            cwd=root,
            env=env,
            capture_output=True,
            text=True,
            check=False,
        )

    def _popen(self, root, argv, env):
        return subprocess.Popen(
            ["git", *argv],
            cwd=root,
            env=env,
            stdout=subprocess.PIPE,
            stderr=subprocess.DEVNULL,
            text=True,
        )


class FakeGitDriver(Driver):
    def __init__(self, base):
        super().__init__(base)
        self.fake = FakeGit()

    def _run(self, root, argv, env):
        return self.fake.run(list(argv), cwd=root, env=env)

    def _popen(self, root, argv, env):
        return self.fake.popen(list(argv), cwd=root, env=env)
