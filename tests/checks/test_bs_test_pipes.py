"""When bs-test stops copying from a pipe, on a pipe of the test's."""

import os
import time

import pytest

from bs_checks.suites.pipes import copy_for, copy_what_is_held


def test_the_drain_of_a_pipe_that_is_kept_full_ends_after_1_mib():
    read_end, printer = os.pipe()
    copied = 0

    # Puts back what was copied, as a process that prints without end does.
    def write(chunk):
        nonlocal copied
        copied += len(chunk)
        assert copied <= 2 * 1024**2, "the drain waits for more"
        os.write(printer, chunk)

    with open(read_end, "rb") as pipe, open(printer, "wb"):
        # Small, so that it fits any pipe.
        os.write(printer, bytes(4096))
        copy_what_is_held(pipe, write)

    assert copied == 1024**2


@pytest.mark.slow
def test_a_copy_for_a_time_ends_at_its_limit_though_more_is_waiting():
    read_end, printer = os.pipe()
    chunks = []

    # Returns past the limit, with the chunk back in the pipe.
    def write(chunk):
        chunks.append(chunk)
        assert len(chunks) == 1, "the copy goes on past its limit"
        time.sleep(0.1)
        os.write(printer, chunk)

    with open(read_end, "rb") as pipe, open(printer, "wb"):
        os.write(printer, b"x")
        open_still = copy_for(0.05, pipe, write)

    assert (open_still, chunks) == (True, [b"x"])
