"""Which paths a formatter run takes, from what git lists."""

import pytest

from bs_checks import selection
from bs_checks.selection import Changes, markdown_files


@pytest.mark.parametrize(
    "changes,take_all,want",
    [
        pytest.param(
            Changes(
                changed=("c.md", "a.md"),
                untracked=("b.md", "a.md"),
                tracked=("a.md", "c.md", "old.md"),
            ),
            False,
            ["a.md", "b.md", "c.md"],
            id="a run takes changed and untracked files, sorted, each once",
        ),
        pytest.param(
            Changes(
                changed=("gone.md",),
                untracked=("new.md",),
                tracked=("old.md", "a.md"),
            ),
            True,
            ["a.md", "old.md"],
            id="a run that takes all takes the tracked files and no other",
        ),
        pytest.param(
            Changes(
                changed=("a.md", "b.markdown", "c.MD", "d.Md", "e.mdx"),
                untracked=("f.txt", "md"),
                tracked=(),
            ),
            False,
            ["a.md", "b.markdown", "c.MD"],
            id="only names ending .md, .markdown or .MD are markdown",
        ),
    ],
)
def test_markdown_files_picks_the_paths_to_format(changes, take_all, want):
    assert markdown_files(changes, take_all) == want


@pytest.mark.parametrize(
    "file_types,paths,want",
    [
        pytest.param(
            "go\n",
            ["a.go", "b.txt", "c.go"],
            ["a.go", "c.go"],
            id="a formatter takes the files of its type, in the order given",
        ),
        pytest.param(
            "py go\n",
            ["a.go", "b.py", "c.txt", "d.go"],
            ["a.go", "b.py", "d.go"],
            id="a formatter of two types takes both, in path order",
        ),
        pytest.param(
            "go\n",
            ["a.GO", "b.ego", "cgo", "go", "d.go.txt", "web/e.go"],
            ["web/e.go"],
            id="a type matches only a name ending in a dot and it, same case",
        ),
        pytest.param(
            "go\n",
            ["b.txt"],
            None,
            id="a formatter with no matching file is not run",
        ),
        pytest.param(
            "*\n",
            ["a.go", "b.txt"],
            [],
            id="a star formatter is run and takes no file",
        ),
        pytest.param(
            "*\n",
            [],
            [],
            id="a star formatter is run when no file is taken",
        ),
    ],
)
def test_formatter_files_picks_what_a_formatter_is_run_with(
    file_types, paths, want
):
    assert selection.formatter_files(file_types, paths) == want
