"""Running script/fmt and the suites, and stopping what runs."""

import contextlib
import os
import signal
import subprocess
import time
from dataclasses import dataclass

from bs_checks.suites.pipes import copy_for, copy_what_is_held

_STOPS = (signal.SIGINT, signal.SIGTERM)
# Seconds between two looks at a running program and at a stop.
_LOOK = 0.05


class LogError(Exception):
    """The log could not be written; the message is the system's reason."""


class Stop:
    """The first stop signal this process got; number is None before one."""

    def __init__(self):
        self.number = None

    def __call__(self, number, frame):
        if self.number is None:
            self.number = number


@contextlib.contextmanager
def stop_signals():
    """Note Ctrl-C and SIGTERM in the yielded Stop instead of dying of them."""
    stop = Stop()
    before = {number: signal.signal(number, stop) for number in _STOPS}
    try:
        yield stop
    finally:
        for number, handler in before.items():
            signal.signal(number, handler)


@dataclass(frozen=True)
class Ran:
    """A run that was not stopped.

    returncode is as subprocess gives it, and None when the program could not
    be started, for which not_started is the system's reason. output is what
    the log got under the heading, with a byte that is not UTF-8 kept as a
    surrogate.
    """

    milliseconds: int
    returncode: int | None = None
    not_started: str | None = None
    output: str = ""


class Runner:
    """Runs programs at root and copies what they print to the log.

    env is what each program gets, log a file open for appending and reading
    bytes, stop the Stop to obey and clock returns nanoseconds.
    """

    def __init__(self, root, env, log, stop, clock):
        self._root = root
        self._env = env
        self._log = log
        self._stop = stop
        self._clock = clock

    def run(self, path, heading, args=()):
        """Run the program at path under heading in the log.

        Returns the Ran, or None when a stop came before it had ended. Raises
        LogError when the log cannot be written.
        """
        if self._stop.number is not None:
            return None
        self._write(os.fsencode(f"== {heading}\n"))
        printed_from = self._log.seek(0, os.SEEK_END)
        started = self._clock()
        returncode, not_started = None, None
        try:
            child = self._start([str(self._root / path), *args])
        except OSError as err:
            not_started = err.strerror
            self._write(os.fsencode(f"cannot be started: {err}\n"))
        else:
            returncode = self._wait_for(child)
        milliseconds = (self._clock() - started) // 1_000_000
        self._end_the_line()
        if self._stop.number is not None:
            return None
        output = self._read_from(printed_from)
        return Ran(milliseconds, returncode, not_started, output)

    def record(self, text):
        """Write text to the log, under what the last program printed.

        Raises LogError when the log cannot be written.
        """
        self._write(text.encode())

    def _write(self, data):
        """Write all of data to the log; every write to it goes through here."""
        left = memoryview(data)
        try:
            # One write of an unbuffered file may take only part of the data.
            while left:
                left = left[self._log.write(left) :]
        except OSError as err:
            raise LogError(err.strerror) from err

    def _start(self, command):
        """Start command in a process group of its own, printing into a pipe.

        stdout and stderr share the pipe, which keeps the order of what is
        printed. The program never holds the log, so it cannot erase it.
        Raises OSError when the command cannot be started.
        """
        return subprocess.Popen(
            command,
            cwd=self._root,
            env=self._env,
            stdin=subprocess.DEVNULL,
            stdout=subprocess.PIPE,
            stderr=subprocess.STDOUT,
            start_new_session=True,
        )

    def _wait_for(self, child):
        """Copy what the started child prints to the log and return its end.

        A stop is sent to the whole group as SIGTERM, once: sh makes what it
        starts with `&` ignore the SIGINT of Ctrl-C. After a stop this returns
        only when every process of the group has ended, reaped or not, however
        long that takes. What the pipe holds once they have ended is copied;
        a process that keeps the pipe open is not waited for.

        An error, such as a LogError, is raised only once every process of the
        group has ended: they get SIGTERM, unless one was already sent, and
        what they go on to print is dropped.
        """
        with child.stdout as pipe:
            sent = False
            try:
                while child.returncode is None:
                    if self._stop.number is not None and not sent:
                        _terminate_group(child.pid)
                        sent = True
                    if copy_for(_LOOK, pipe, self._write):
                        child.poll()
                    else:
                        with contextlib.suppress(subprocess.TimeoutExpired):
                            child.wait(timeout=_LOOK)
                if self._stop.number is not None:
                    # The stop may have come as the child ended, with others
                    # running.
                    if not sent:
                        _terminate_group(child.pid)
                        sent = True
                    _wait_for_group(child, pipe, self._write)
                copy_what_is_held(pipe, self._write)
            except BaseException:
                if not sent:
                    _terminate_group(child.pid)
                _wait_for_group(child, pipe, _drop)
                raise
        return child.returncode

    def _read_from(self, offset):
        self._log.seek(offset)
        return self._log.read().decode(errors="surrogateescape")

    def _end_the_line(self):
        # A suite may have emptied the log by its name.
        if not self._log.seek(0, os.SEEK_END):
            return
        self._log.seek(-1, os.SEEK_END)
        if self._log.read(1) != b"\n":
            self._write(b"\n")


def _wait_for_group(child, pipe, write):
    """Wait until child and every process of its group have ended.

    What arrives on pipe meanwhile is given to write.
    """
    while child.poll() is None or _group_is_left(child.pid):
        if not copy_for(_LOOK, pipe, write):
            time.sleep(_LOOK)


def _drop(chunk):
    """Take what a program prints once the log is given up on."""


def _terminate_group(group):
    # A group with no process left has nothing to stop; macOS answers
    # PermissionError for one that holds only zombies.
    with contextlib.suppress(ProcessLookupError, PermissionError):
        os.killpg(group, signal.SIGTERM)


def _group_is_left(group):
    """Tell whether the group holds a process that has not ended."""
    # PermissionError means the group has processes that may not be signalled,
    # as another user's, or on macOS only zombies, so their states decide.
    try:
        os.killpg(group, 0)
    except ProcessLookupError:
        return False
    except PermissionError:
        pass
    # macOS has no /proc.
    if os.path.exists("/proc/self/stat"):
        states = _states_from_proc(group)
    else:
        states = _states_from_ps(group)
    # A listing that shows no member is hidden or half read and settles
    # nothing: the next look's killpg does.
    return not states or any(state != "Z" for state in states)


def _states_from_proc(group):
    """Return the state letter of each process of the group that /proc shows."""
    states = []
    for name in os.listdir("/proc"):
        if not name.isdigit():
            continue
        path = f"/proc/{name}/stat"
        # A process may vanish between the listing and the read.
        with contextlib.suppress(OSError), open(path, "rb") as f:
            # The fields after the name, which may itself hold ")" or spaces:
            # state, parent, process group.
            state, _, pgid = f.read().rpartition(b")")[2].split()[:3]
            if int(pgid) == group:
                states.append(state.decode())
    return states


def _states_from_ps(group):
    """Return the state letter of each process of the group that ps shows."""
    # A ps that fails, as one Ctrl-C reaches too, shows less and the next look
    # runs it again.
    listed = subprocess.run(
        ["/bin/ps", "-A", "-o", "pgid=,stat="],
        stdin=subprocess.DEVNULL,
        capture_output=True,
        text=True,
        check=False,
    )
    rows = (line.split() for line in listed.stdout.splitlines())
    return [row[1][0] for row in rows if len(row) == 2 and row[0] == str(group)]
