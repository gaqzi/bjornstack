"""The suspected_flaky marker: its note joins the failure of a real-git case, and nothing else.

One small test file runs in a pytest of its own, under the hooks that the
inner run's own conftest (written by `inner_conftest`) registers, and each
case reads the output of that run.
"""

import re

import pytest

pytest_plugins = ["pytester"]

NOTE = "NOTE-FOR-THE-NEXT-READER"

CASES = f'''
import pytest

@pytest.fixture(params=["fake", "real"])
def git(request):
    return request.param

@pytest.mark.suspected_flaky("{NOTE}")
def test_marked(git):
    assert False

def test_unmarked(git):
    assert False
'''


INNER_CONFTEST = """
from dispatch_scripts.suspected_flaky import (
    check_suspected_flaky,
    pytest_runtest_makereport,
)

def pytest_collection_modifyitems(items):
    check_suspected_flaky(items)
"""


@pytest.fixture
def failure_output(pytester):
    """The failure output of each failed test of CASES, by test id."""
    pytester.makeconftest(INNER_CONFTEST)
    pytester.makepyfile(CASES)
    # -rN: with CI set, the short summary repeats a failure's whole message,
    # note included, inside what is read here as the last case's output.
    text = pytester.runpytest_inprocess("--tb=short", "-rN").stdout.str()
    parts = re.split(r"^_+ (\S+) _+$", text, flags=re.MULTILINE)
    return dict(zip(parts[1::2], parts[2::2]))


def test_a_failing_real_case_with_the_marker_shows_the_note(failure_output):
    assert NOTE in failure_output["test_marked[real]"]


@pytest.mark.parametrize(
    "case",
    [
        "test_marked[fake]",
        "test_unmarked[fake]",
        "test_unmarked[real]",
    ],
)
def test_any_other_failing_case_shows_no_note(failure_output, case):
    assert NOTE not in failure_output[case]



@pytest.mark.parametrize(
    "body, complaint",
    [
        (
            '@pytest.mark.suspected_flaky("note")\ndef test_x():\n    pass',
            "test_inner.py::test_x: suspected_flaky needs the git param",
        ),
        (
            "@pytest.fixture(params=['real'])\ndef git(request):\n    return 1\n\n"
            "@pytest.mark.suspected_flaky\ndef test_x(git):\n    pass",
            "test_inner.py::test_x[real]: suspected_flaky needs its note as an argument",
        ),
    ],
    ids=["no git param", "no note"],
)
def test_a_marker_that_cannot_print_its_note_is_an_error_at_collection(
    pytester, body, complaint
):
    pytester.makeconftest(INNER_CONFTEST)
    pytester.makepyfile(test_inner="import pytest\n\n" + body)

    result = pytester.runpytest_inprocess()

    assert (result.ret, complaint in result.stderr.str()) == (
        pytest.ExitCode.USAGE_ERROR,
        True,
    )
