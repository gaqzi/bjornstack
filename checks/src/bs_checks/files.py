"""Formatting and measuring one file on disk."""

from pathlib import Path

from bs_checks.blocks import BrokenBlock, format_around_blocks
from bs_checks.markdown import FormatError
from bs_checks.size import size_report


def is_plain_file(root, name):
    """Say whether name is a file on disk with no symlink on the way to it.

    name is relative to root. A symlink at name or at a directory between it
    and root makes the answer no; one at root or above it does not count.
    """
    relative = Path(name)
    # The last parent of a relative path is ".", which is root itself.
    below_root = [relative, *relative.parents][:-1]
    if any((root / part).is_symlink() for part in below_root):
        return False
    return (root / relative).is_file()


def read_if_present(path):
    """Return the bytes of the file at path, or None when there is none.

    Raises OSError when there is one that cannot be read.
    """
    try:
        return path.read_bytes()
    except FileNotFoundError:
        return None


def format_file(root, name, format_markdown, write):
    """Format the file name in root and return what to report, or None.

    format_markdown takes and returns a str, and raises FormatError. With
    write false the file is not changed, and one that would change is
    reported. A file that is_plain_file says no to is left alone. The report
    is the rest of a sentence that starts with the file's name.
    """
    if not is_plain_file(root, name):
        return None
    path = root / name
    try:
        # Bytes, so that no line ending is translated either way.
        text = path.read_bytes().decode()
        formatted = format_around_blocks(text, format_markdown)
        if formatted == text:
            return None
        if not write:
            return "is not formatted."
        path.write_bytes(formatted.encode())
    except OSError as err:
        return f"could not be read or written: {err.strerror}."
    except UnicodeDecodeError as err:
        return f"is not UTF-8: {err.reason} at byte {err.start}."
    except BrokenBlock as err:
        return f'has a broken managed block at the marker "{err.marker}".'
    except FormatError as err:
        return f"could not be formatted: {err}"
    return None


def length_report(root, name, read_on_main):
    """Return what to report about the length of name in root, or None.

    read_on_main returns the file's bytes on main, and is called only when
    they decide the answer; it is None when main does not have the file. A
    file that is_plain_file says no to is left alone. The report is the rest
    of a sentence that starts with the file's name.
    """
    if not is_plain_file(root, name):
        return None
    path = root / name
    try:
        content = path.read_bytes()
    except OSError as err:
        return f"could not be read: {err.strerror}."
    report = size_report(content, None)
    if report is None or read_on_main is None:
        return report
    return size_report(content, read_on_main())
