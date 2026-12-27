"""Which files are refused for being too long, from their bytes."""

import pytest

from bs_checks.size import size_report

ADVICE = (
    "This file is over 2,000 lines. Before moving anything, work out why it"
    " is this long: is an abstraction missing, or is it doing several jobs?\n"
    "\n"
    "Then put the things that change together in one place. The file's git"
    " history shows what has changed together so far. Where one change would"
    " still touch several files, propose the refactoring that would bring it"
    " into one."
)


def lines(count):
    return b"x\n" * count


def with_first_nul_at(byte):
    """A file of 2,001 lines whose first NUL is byte number byte, from 1."""
    return b"x" * (byte - 1) + b"\0" + b"\n" * 2001


@pytest.mark.parametrize(
    "content,on_main,want",
    [
        pytest.param(
            lines(2000),
            None,
            None,
            id="a new file of 2,000 lines passes",
        ),
        pytest.param(
            lines(2001),
            None,
            "has 2,001 lines.\n" + ADVICE,
            id="a new file of 2,001 lines is refused with what to do",
        ),
        pytest.param(
            lines(2001),
            lines(1999),
            "has 2,001 lines, up from 1,999 on main.\n" + ADVICE,
            id="a file that grew past the limit is refused",
        ),
        pytest.param(
            lines(2099),
            lines(2100),
            None,
            id="a file over the limit that got shorter passes",
        ),
        pytest.param(
            lines(2100),
            lines(2100),
            None,
            id="a file over the limit that kept its length passes",
        ),
        pytest.param(
            lines(2101),
            lines(2100),
            "has 2,101 lines, up from 2,100 on main.\n" + ADVICE,
            id="a file over the limit that grew by one line is refused",
        ),
        pytest.param(
            lines(2000) + b"x",
            None,
            None,
            id="a last line without a newline is not counted",
        ),
        pytest.param(
            b"x\rx\n" * 2000,
            None,
            None,
            id="a carriage return alone does not end a line",
        ),
        pytest.param(
            with_first_nul_at(1),
            None,
            None,
            id="a file whose first byte is NUL is binary and passes",
        ),
        pytest.param(
            with_first_nul_at(8000),
            None,
            None,
            id="a file with its first NUL at byte 8,000 is binary and passes",
        ),
        pytest.param(
            with_first_nul_at(8001),
            None,
            "has 2,001 lines.\n" + ADVICE,
            id="a file with its first NUL at byte 8,001 is refused",
        ),
    ],
)
def test_size_report_refuses_a_file_over_the_limit_that_grew(
    content, on_main, want
):
    assert size_report(content, on_main) == want
