"""The settings bs-fmt runs mdformat with."""

import pytest

from bs_checks.markdown import COMMAND, FormatError, format_markdown


def stand_in(tmp_path, script):
    """Write a shell script to stand in for mdformat and return its path."""
    other = tmp_path / "other-mdformat"
    other.write_text(f"#!/usr/bin/env sh\n{script}\n")
    other.chmod(0o755)
    return str(other)


def test_mdformat_wraps_at_72_and_numbers_lists_from_stdin():
    assert COMMAND == ("mdformat", "--wrap", "72", "--number", "-")


def test_the_mdformat_given_is_run_with_the_same_settings(tmp_path):
    # Stands in for mdformat: its arguments, then what it read.
    other = stand_in(tmp_path, 'echo "$@"\ncat')

    got = format_markdown("text\n", mdformat=other)

    assert got == "--wrap 72 --number -\ntext\n"


def exiting_1(tmp_path):
    return stand_in(tmp_path, "echo 'cannot parse' >&2\nexit 1")


def not_there(tmp_path):
    return str(tmp_path / "no-mdformat")


@pytest.mark.parametrize(
    "arrange,facts",
    [
        pytest.param(
            exiting_1,
            ["exit status 1", "cannot parse"],
            id="an mdformat that exits 1 fails with its status and stderr",
        ),
        pytest.param(
            not_there,
            ["No such file or directory", "no-mdformat"],
            id="an mdformat that cannot be started fails with the reason",
        ),
    ],
)
def test_a_failed_mdformat_is_a_format_error(tmp_path, arrange, facts):
    other = arrange(tmp_path)

    with pytest.raises(FormatError) as raised:
        format_markdown("text\n", mdformat=other)

    assert_message_holds(str(raised.value), facts)


def assert_message_holds(message, facts):
    assert [fact for fact in facts if fact not in message] == [], message
