"""Which paths a formatter run takes, from what git lists."""

import pytest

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
