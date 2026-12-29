"""Copying what arrives on a pipe."""

import os
import select
import time

_CHUNK = 64 * 1024
# The most a pipe holds: Linux lets one grow to 1 MiB, macOS to 64 KiB.
_PIPE_HOLDS = 1024 * 1024


def copy_for(seconds, pipe, write):
    """Give what arrives on pipe to write for seconds.

    Returns False, at once, when the pipe has ended.
    """
    until = time.monotonic() + seconds
    while (left := until - time.monotonic()) > 0:
        if select.select([pipe], [], [], left)[0]:
            chunk = os.read(pipe.fileno(), _CHUNK)
            if not chunk:
                return False
            write(chunk)
    return True


def copy_what_is_held(pipe, write):
    """Give what the pipe holds now to write, without waiting for more."""
    copied = 0
    # A process that prints without end refills the pipe, hence the bound.
    while copied < _PIPE_HOLDS and select.select([pipe], [], [], 0)[0]:
        chunk = os.read(pipe.fileno(), _CHUNK)
        if not chunk:
            return
        write(chunk)
        copied += len(chunk)
