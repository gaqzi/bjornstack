"""Which of the paths git lists a run takes."""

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


@dataclass(frozen=True)
class Comparison:
    """The working tree beside the commit where the branch left main.

    base is that commit, or None when there is nothing to compare with, and
    then changed, renamed and on_base are empty. changed are the tracked
    paths that differ from base, renamed maps the new path of each renamed
    file to its old one, and on_base are the paths base has. untracked and
    tracked are as in Changes.
    """

    base: str | None
    changed: tuple[str, ...]
    renamed: dict[str, str]
    on_base: frozenset[str]
    untracked: tuple[str, ...]
    tracked: tuple[str, ...]


def counted_files(comparison):
    """Return the files the size check counts, sorted by path, each once.

    They are the changed and the untracked paths, or the tracked and the
    untracked ones when there is nothing to compare with. Each comes as a
    pair of the path and the path it has in base, or None when base does not
    have it.
    """
    paths = comparison.changed
    if comparison.base is None:
        paths = comparison.tracked
    counted = []
    for path in sorted(set(paths + comparison.untracked)):
        old = comparison.renamed.get(path, path)
        counted.append((path, old if old in comparison.on_base else None))
    return counted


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
