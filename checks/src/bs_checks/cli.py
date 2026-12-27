"""The bs-fmt command."""

import os
import sys

from bs_checks import markdown
from bs_checks.files import format_file
from bs_checks.repository import GitError, read_changes
from bs_checks.selection import markdown_files


def main(
    argv=None,
    version="unknown",
    environ=None,
    format_markdown=markdown.format_markdown,
) -> int:
    """Format the markdown of the working directory's repository.

    argv is the arguments after the command's name, sys.argv's when None, and
    environ the environment, os.environ when None. format_markdown takes and
    returns a str, and raises markdown.FormatError.

    With no argument the changed files are formatted, with `--all` every
    tracked file. When CI is set to anything but the empty string, every
    tracked file is checked and none is written. A lone `--version` prints
    the version.

    Returns the exit status: 0 when every file passed, 1 when one did not,
    with a line on stderr for each, and 2 for another argument or a git
    failure, with no file changed.
    """
    args = sys.argv[1:] if argv is None else argv
    if args == ["--version"]:
        print(f"bs-fmt {version}")
        return 0
    if args not in ([], ["--all"]):
        print("usage: script/fmt [--all]", file=sys.stderr)
        return 2
    try:
        root, changes = read_changes()
    except GitError as err:
        print(f"Error: {_printable(str(err))}", file=sys.stderr)
        return 2
    ci = bool((os.environ if environ is None else environ).get("CI"))
    status = 0
    for name in markdown_files(changes, take_all=ci or args == ["--all"]):
        report = format_file(root, name, format_markdown, write=not ci)
        if report is not None:
            shown = _printable(name)
            print(
                f'Error: File "{shown}" {_printable(report)}',
                file=sys.stderr,
            )
            status = 1
    return status


def _printable(text):
    """Return text with each non-printable character as repr writes it."""
    return "".join(c if c.isprintable() else repr(c)[1:-1] for c in text)
