"""Running mdformat on a piece of markdown."""

import os
import subprocess

COMMAND = ("mdformat", "--wrap", "72", "--number", "-")


class FormatError(Exception):
    """mdformat could not format the text; the message says why."""


def format_markdown(text, mdformat=COMMAND[0]):
    """Return text as mdformat writes it, with LF line endings.

    mdformat is the program to run, found on PATH when it is a bare name.
    Raises FormatError.
    """
    # A project's PYTHONPATH would swap the modules of the tested mdformat.
    env = {k: v for k, v in os.environ.items() if k != "PYTHONPATH"}
    try:
        done = subprocess.run(
            (mdformat, *COMMAND[1:]),
            input=text.encode(),
            env=env | {"PYTHONUTF8": "1"},
            capture_output=True,
            check=False,
        )
    except OSError as err:
        raise FormatError(f"{COMMAND[0]} did not start: {err}") from err
    if done.returncode != 0:
        said = done.stderr.decode(errors="replace").strip()
        raise FormatError(
            f"{COMMAND[0]}: exit status {done.returncode}: {said}"
        )
    return done.stdout.decode()
