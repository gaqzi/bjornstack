"""The bs-fmt command."""

import os
import sys
from functools import partial

from bs_checks import markdown
from bs_checks.exemptions import BrokenList, is_exempt, parse_exemptions
from bs_checks.files import format_file, length_report, read_if_present
from bs_checks.formatters import DIRECTORY, formatter_names, run_formatter
from bs_checks.repository import (
    GitError,
    read_changes,
    read_committed,
    read_comparison,
)
from bs_checks.selection import counted_files, markdown_files, taken_paths
from bs_checks.size import is_lock_file

# The names of the shared checks, which a project's formatter may not take.
_SHARED_CHECKS = ("markdown", "size")
# The project's list of the files that a shared check leaves alone.
_EXEMPTIONS = ".bjornstack/checks.toml"


def main(
    argv=None,
    version="unknown",
    environ=None,
    format_markdown=markdown.format_markdown,
) -> int:
    """Format and check the files of the working directory's repository.

    argv is the arguments after the command's name, sys.argv's when None, and
    environ the environment CI is read from, os.environ when None.
    format_markdown takes and returns a str, and raises markdown.FormatError.

    The markdown files are formatted first, then each executable file in the
    repository's script/fmt.d/ is run on its own files, in name order, with
    the process's environment. With no argument the changed files are taken,
    with `--all` every tracked file. When CI is set to anything but the empty
    string, every tracked file is checked and the formatters are told to
    write nothing. A lone `--version` prints the version.

    Last, in every mode, each file changed since the branch left main that is
    too long and has grown is refused; with nothing to compare with, each
    file that is too long. A known lock file and a file that says it is
    generated are never refused for their length.

    The shared checks, markdown and size, leave alone the files that the
    repository's .bjornstack/checks.toml lists for them; the project's own
    formatters still get them.

    Returns the exit status: 0 when every file and formatter passed, 1 when
    one did not or git failed after the formatters ran, with an `Error:` on
    stderr for each, and 2 for another argument, a git failure before that, a
    formatter named like a shared check or a list that cannot be read or is
    broken, with no file changed.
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
    exemptions = _read_exemptions(root)
    if exemptions is None:
        return 2
    ci = bool((os.environ if environ is None else environ).get("CI"))
    take_all = ci or args == ["--all"]
    status = 0
    for name in markdown_files(changes, take_all):
        if is_exempt(name, "markdown", exemptions):
            continue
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
    if not _check_lengths(root, exemptions):
        status = 1
    return status


def _printable(text):
    """Return text with each non-printable character as repr writes it."""
    return "".join(c if c.isprintable() else repr(c)[1:-1] for c in text)


def _read_exemptions(root):
    """Return the exemptions root's list holds, none without the list.

    A list that cannot be read or is broken is reported, and gives None.
    """
    try:
        content = read_if_present(root / _EXEMPTIONS)
        if content is None:
            return ()
        return parse_exemptions(content, _SHARED_CHECKS)
    except OSError as err:
        mistakes = [f"could not be read: {err.strerror}."]
    except BrokenList as err:
        mistakes = err.mistakes
    for mistake in mistakes:
        shown = _printable(mistake)
        print(f'Error: File "{_EXEMPTIONS}" {shown}', file=sys.stderr)
    return None


def _check_lengths(root, exemptions):
    """Report each file refused for its length and say whether all passed.

    A git failure is reported too, and does not pass.
    """
    passed = True
    try:
        comparison = read_comparison(root)
        for name, old in counted_files(comparison):
            if is_lock_file(name) or is_exempt(name, "size", exemptions):
                continue
            read_on_main = None
            if old is not None:
                read_on_main = partial(
                    read_committed, root, comparison.base, old
                )
            report = length_report(root, name, read_on_main)
            if report is not None:
                shown = _printable(name)
                print(f'Error: File "{shown}" {report}', file=sys.stderr)
                passed = False
    except GitError as err:
        print(f"Error: {_printable(str(err))}", file=sys.stderr)
        return False
    return passed
