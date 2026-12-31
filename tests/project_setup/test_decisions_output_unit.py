"""Unit tests of output_refusal, the check that script/decisions will not write through a link.

The rule is about the filesystem, so each case builds the shape under a
tmp_path (the current directory for the test) and passes the output path as
an argument: the same path a configurable output will pass later.
"""

import os
from dataclasses import dataclass, replace

import pytest

from project_setup.scripts import load_script

decisions = load_script("decisions")

OUT = os.path.join("docs", "decisions.md")


def refusal_for(layout, monkeypatch, tmp_path):
    monkeypatch.chdir(tmp_path)
    layout(tmp_path)
    return decisions.output_refusal(OUT)


def nothing_yet(root):
    pass


def real_docs_without_index(root):
    (root / "docs").mkdir()


def regular_index(root):
    real_docs_without_index(root)
    (root / "docs" / "decisions.md").write_text("# Decisions\n")


def outside_directory(root):
    (root / "outside").mkdir()
    (root / "outside" / "file").write_text("OUTSIDE")


def docs_linked_to_a_directory(root):
    outside_directory(root)
    (root / "docs").symlink_to(root / "outside")


def index_linked_to_a_file(root):
    real_docs_without_index(root)
    outside_directory(root)
    (root / "docs" / "decisions.md").symlink_to(root / "outside" / "file")


def index_that_is_a_directory(root):
    real_docs_without_index(root)
    outside_directory(root)
    (root / "docs" / "decisions.md").mkdir()
    (root / "docs" / "decisions.md" / "keep").write_text("kept")


LINK_REFUSAL = "script/decisions: docs or docs/decisions.md is a symlink; refusing to write through it"
NOT_REGULAR_REFUSAL = "script/decisions: docs/decisions.md exists and is not a regular file; refusing to replace it"


@dataclass(frozen=True)
class Refused:
    """What output_refusal said and what the tree looks like after it returned."""

    refusal: str
    docs_is_link: bool
    index_is_link: bool
    index_entries: (
        tuple  # names inside docs/decisions.md when it is a directory, else ()
    )
    outside: tuple  # (name, text) pairs held by the outside directory


def refused(overrides=None):
    """The outside directory untouched, nothing linked, the link refusal given."""
    default = Refused(
        refusal=LINK_REFUSAL,
        docs_is_link=False,
        index_is_link=False,
        index_entries=(),
        outside=(("file", "OUTSIDE"),),
    )
    return replace(default, **(overrides or {}))


def refused_after(layout, monkeypatch, tmp_path):
    refusal = refusal_for(layout, monkeypatch, tmp_path)
    index = tmp_path / "docs" / "decisions.md"
    return Refused(
        refusal=refusal,
        docs_is_link=(tmp_path / "docs").is_symlink(),
        index_is_link=index.is_symlink(),
        index_entries=tuple(sorted(p.name for p in index.iterdir()))
        if index.is_dir()
        else (),
        outside=tuple(
            sorted((p.name, p.read_text()) for p in (tmp_path / "outside").iterdir())
        ),
    )


def test_an_output_with_no_docs_directory_yet_is_not_refused(monkeypatch, tmp_path):
    assert refusal_for(nothing_yet, monkeypatch, tmp_path) is None


@pytest.mark.parametrize(
    "layout",
    [
        pytest.param(real_docs_without_index, id="a real docs directory with no index"),
        pytest.param(regular_index, id="a regular file as the index"),
    ],
)
def test_an_output_that_is_absent_or_a_regular_file_under_a_real_directory_is_not_refused(
    layout, monkeypatch, tmp_path
):
    assert refusal_for(layout, monkeypatch, tmp_path) is None


@pytest.mark.parametrize(
    "layout, want",
    [
        pytest.param(
            docs_linked_to_a_directory,
            refused({"docs_is_link": True}),
            id="docs is a link to a directory",
        ),
        pytest.param(
            index_linked_to_a_file,
            refused({"index_is_link": True}),
            id="the index is a link to a file",
        ),
        pytest.param(
            index_that_is_a_directory,
            refused({"refusal": NOT_REGULAR_REFUSAL, "index_entries": ("keep",)}),
            id="the index is a directory",
        ),
    ],
)
def test_an_output_that_is_a_link_or_not_a_regular_file_is_refused_and_the_tree_is_left_as_it_was(
    layout, want, monkeypatch, tmp_path
):
    assert refused_after(layout, monkeypatch, tmp_path) == want
