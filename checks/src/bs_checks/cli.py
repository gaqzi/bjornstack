"""The bs-fmt command."""

import os
import sys

from bs_checks import markdown
from bs_checks.files import format_file
from bs_checks.formatters import DIRECTORY, formatter_names, run_formatter
from bs_checks.repository import GitError, read_changes
from bs_checks.selection import markdown_files, taken_paths

# The names of the shared checks, which a project's formatter may not take.
_SHARED_CHECKS = ("markdown", "size")


def main(
    argv=None,
    version="unknown",
    environ=None,
    format_markdown=markdown.format_markdown,
) -> int:
    """Format the files of the working directory's repository.

    argv is the arguments after the command's name, sys.argv's when None, and
    environ the environment CI is read from, os.environ when None.
    format_markdown takes and returns a str, and raises markdown.FormatError.

    The markdown files are formatted first, then each executable file in the
    repository's script/fmt.d/ is run on its own files, in name order, with
    the process's environment. With no argument the changed files are taken,
    with `--all` every tracked file. When CI is set to anything but the empty
    string, every tracked file is checked and the formatters are told to
    write nothing. A lone `--version` prints the version.

    Returns the exit status: 0 when every file and formatter passed, 1 when
    one did not, with a line on stderr for each, and 2 for another argument,
    a git failure or a formatter named like a shared check, with no file
    changed.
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
    formatters = formatter_names(root)
    refused = [name for name in formatters if name in _SHARED_CHECKS]
    for name in refused:
        print(
            f'Error: File "{DIRECTORY}/{name}" is named like a shared check.'
            " Remove it or give it another name.",
            file=sys.stderr,
        )
    if refused:
        return 2
    ci = bool((os.environ if environ is None else environ).get("CI"))
    take_all = ci or args == ["--all"]
    status = 0
    for name in markdown_files(changes, take_all):
        report = format_file(root, name, format_markdown, write=not ci)
        if report is not None:
            shown = _printable(name)
            print(
                f'Error: File "{shown}" {_printable(report)}',
                file=sys.stderr,
            )
            status = 1
    paths = taken_paths(changes, take_all)
    for name in formatters:
        if not run_formatter(root, name, paths, check=ci):
            shown = _printable(name)
            print(f"Error: {DIRECTORY}/{shown} failed", file=sys.stderr)
            status = 1
    return status


def _printable(text):
    """Return text with each non-printable character as repr writes it."""
    return "".join(c if c.isprintable() else repr(c)[1:-1] for c in text)
