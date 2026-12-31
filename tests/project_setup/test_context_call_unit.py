"""Solitary unit tests of how script/context reads its call.

parse_call takes what follows `script/context` and returns a Call(bead_id,
claim, area), or raises NotACall: its lines are what is printed on stderr
before the usage, empty when only the usage is. Nothing is read or claimed
to decide that; the wiring is proved in test_context_refusal_inprocess.py.
"""

import pytest

from project_setup.scripts import load_script

context = load_script("context")

USAGE_ONLY = []


def a_call(**overrides):
    return context.Call(**{"bead_id": "B", "claim": False, "area": None, **overrides})


def refusal_lines(args):
    with pytest.raises(context.NotACall) as err:
        context.parse_call(args)
    return err.value.lines


def test_a_bead_id_alone_is_a_call_for_that_bead_without_a_claim():
    assert context.parse_call(["B"]) == a_call()


VALID = [
    ("the id then --claim", ["B", "--claim"], a_call(claim=True)),
    ("--claim then the id", ["--claim", "B"], a_call(claim=True)),
    (
        "--area with two areas",
        ["--area", "api,web"],
        a_call(bead_id=None, area="api,web"),
    ),
    ("an empty argument before the id", ["", "B"], a_call()),
]


@pytest.mark.parametrize("name, args, parsed", VALID, ids=[c[0] for c in VALID])
def test_a_call_that_can_be_read_is_parsed(name, args, parsed):
    assert context.parse_call(args) == parsed


REFUSALS = [
    (
        "an unknown flag before an id",
        ["--claim", "--watch", "B"],
        ["script/context: unknown flag: --watch"],
    ),
    ("two ids", ["B", "C", "--claim"], ["script/context: more than one id: B C"]),
    (
        "an id then an empty argument",
        ["B", ""],
        ["script/context: more than one id: B "],
    ),
    (
        "an id, --claim, then an empty argument",
        ["B", "--claim", ""],
        ["script/context: more than one id: B "],
    ),
    ("two empty arguments", ["", ""], USAGE_ONLY),
    ("--claim alone", ["--claim"], USAGE_ONLY),
    ("no arguments", [], USAGE_ONLY),
    ("--area without an area", ["--area"], USAGE_ONLY),
    ("--area with an empty area", ["--area", ""], USAGE_ONLY),
    ("--area with an id", ["--area", "api", "B"], USAGE_ONLY),
    ("--area with --claim", ["--area", "api", "--claim"], USAGE_ONLY),
]


@pytest.mark.parametrize("name, args, lines", REFUSALS, ids=[c[0] for c in REFUSALS])
def test_a_call_that_cannot_be_read_is_refused(name, args, lines):
    assert refusal_lines(args) == lines


FLAT_FLAGS = [
    ("a space", "--wa tch"),
    ("a line separator", "--wa\u2028tch"),
    ("an escape", "--wa\x1btch"),
    ("a next-line character", "--wa\x85tch"),
]


@pytest.mark.parametrize("name, flag", FLAT_FLAGS, ids=[c[0] for c in FLAT_FLAGS])
def test_an_unknown_flag_is_named_on_one_line(name, flag):
    assert refusal_lines([flag, "B"]) == ["script/context: unknown flag: --wa tch"]


def test_a_second_id_is_named_after_the_first_with_each_flattened():
    assert refusal_lines(["B\n", "C\x1b"]) == [
        "script/context: more than one id: B  C "
    ]
