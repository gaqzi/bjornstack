"""Which of the paths git lists a formatter run takes."""

from dataclasses import dataclass

_MARKDOWN_SUFFIXES = (".md", ".markdown", ".MD")


@dataclass(frozen=True)
class Changes:
    """Paths relative to the repository's root, as git lists them.

    changed are the tracked paths that differ from what the run compares
    with, untracked those git neither tracks nor ignores, and tracked every
    path git tracks.
    """

    changed: tuple[str, ...]
    untracked: tuple[str, ...]
    tracked: tuple[str, ...]


def taken_paths(changes, take_all):
    """Return the paths a formatter run takes, sorted, each once.

    With take_all they are the tracked paths, otherwise the changed and the
    untracked ones.
    """
    paths = changes.tracked if take_all else changes.changed + changes.untracked
    return sorted(set(paths))


def formatter_files(file_types, paths):
    """Return the paths a project's formatter is run with, or None for no run.

    file_types is what the formatter printed: file types without the dot,
    with spaces between them, or `*` alone for a formatter that takes no
    file and always runs, which gives []. Otherwise the paths ending in a
    dot and one of the types are returned, in the order given.
    """
    types = file_types.split()
    if types == ["*"]:
        return []
    suffixes = tuple(f".{word}" for word in types)
    return [path for path in paths if path.endswith(suffixes)] or None


def markdown_files(changes, take_all):
    """Return the markdown paths among the taken ones, sorted."""
    return [
        path
        for path in taken_paths(changes, take_all)
        if path.endswith(_MARKDOWN_SUFFIXES)
    ]
