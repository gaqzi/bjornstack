"""The settings bs-fmt runs mdformat with."""

from bs_checks.markdown import COMMAND


def test_mdformat_wraps_at_72_and_numbers_lists_from_stdin():
    assert COMMAND == ("mdformat", "--wrap", "72", "--number", "-")
