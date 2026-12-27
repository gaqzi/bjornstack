"""Which files a project's .bjornstack/checks.toml leaves alone."""

import pytest

from bs_checks.exemptions import BrokenList, is_exempt, parse_exemptions

_CHECKS = ("markdown", "size")


def entry(path="'a.md'", checks="['size']", why="'recorded output'", extra=""):
    """Return an [[exempt]] table; values are TOML, None leaves a key out."""
    keys = {"path": path, "checks": checks, "why": why}
    lines = [f"{key} = {value}\n" for key, value in keys.items() if value]
    return "[[exempt]]\n" + "".join(lines) + extra


@pytest.mark.parametrize(
    "path,checks,want",
    [
        pytest.param(
            "'data/run/big.md'",
            "['size']",
            (False, True),
            id="an entry for size is skipped by the size check only",
        ),
        pytest.param(
            "'data/run/big.md'",
            "['markdown']",
            (True, False),
            id="an entry for markdown is skipped by the markdown check only",
        ),
        pytest.param(
            "'data/run/big.md'",
            "['markdown', 'size']",
            (True, True),
            id="an entry for both checks is skipped by both",
        ),
        pytest.param(
            "'data/**'",
            "['size']",
            (False, True),
            id="two stars at the end match a file in a folder further down",
        ),
        pytest.param(
            "'data/*'",
            "['size']",
            (False, False),
            id="one star does not match a file in a folder further down",
        ),
    ],
)
def test_a_listed_file_is_skipped_only_by_the_checks_it_names(
    path, checks, want
):
    exemptions = parse_exemptions(
        entry(path=path, checks=checks).encode(), _CHECKS
    )

    got = tuple(
        is_exempt("data/run/big.md", check, exemptions) for check in _CHECKS
    )

    assert got == want


@pytest.mark.parametrize(
    "pattern,path,want",
    [
        pytest.param(
            "a/big.md",
            "web/a/big.md",
            False,
            id="a path is matched from the root",
        ),
        pytest.param(
            "data",
            "data/big.md",
            False,
            id="a folder's name does not match the files in it",
        ),
        pytest.param(
            "data/*",
            "data/big.md",
            True,
            id="one star matches a name in its folder",
        ),
        pytest.param(
            "data/*.md",
            "data/big.md",
            True,
            id="one star matches part of a name",
        ),
        pytest.param(
            "data/**",
            "data/big.md",
            True,
            id="two stars at the end match a file right in the folder",
        ),
        pytest.param(
            "data/**",
            "data/a/b/big.md",
            True,
            id="two stars at the end match a file at any depth",
        ),
        pytest.param(
            "data/**",
            "database/big.md",
            False,
            id="two stars after a folder do not match a longer folder name",
        ),
        pytest.param(
            "a/**/big.md",
            "a/big.md",
            True,
            id="two stars between folders match no folder",
        ),
        pytest.param(
            "a/**/big.md",
            "a/b/c/big.md",
            True,
            id="two stars between folders match several folders",
        ),
        pytest.param(
            "**/big.md",
            "big.md",
            True,
            id="leading two stars match a file at the root",
        ),
        pytest.param(
            "**/big.md",
            "a/b/big.md",
            True,
            id="leading two stars match a file further down",
        ),
        pytest.param(
            "**/big.md",
            "a/xbig.md",
            False,
            id="two stars and a slash do not match part of a file name",
        ),
        pytest.param(
            "data/*",
            "data/.big.md",
            True,
            id="one star matches a name starting with a dot",
        ),
        pytest.param(
            "**/big.md",
            ".cache/big.md",
            True,
            id="two stars match a folder starting with a dot",
        ),
        pytest.param(
            "a?.md",
            "a?.md",
            True,
            id="a question mark matches itself",
        ),
        pytest.param(
            "a?.md",
            "ab.md",
            False,
            id="a question mark matches no other character",
        ),
        pytest.param(
            "[ab].md",
            "[ab].md",
            True,
            id="brackets match themselves",
        ),
        pytest.param(
            "[ab].md",
            "a.md",
            False,
            id="brackets are not a set of characters",
        ),
        pytest.param(
            "a.md",
            "axmd",
            False,
            id="a dot matches only a dot",
        ),
    ],
)
def test_an_entry_path_matches_a_whole_path_from_the_root(pattern, path, want):
    exemptions = parse_exemptions(
        entry(path=f"'{pattern}'").encode(), _CHECKS
    )

    assert is_exempt(path, "size", exemptions) is want


def test_each_entry_of_the_list_exempts_its_own_files():
    content = entry(path="'a.md'") + entry(path="'b.md'")
    exemptions = parse_exemptions(content.encode(), _CHECKS)

    got = [
        is_exempt(path, "size", exemptions)
        for path in ("a.md", "b.md", "c.md")
    ]

    assert got == [True, True, False]


@pytest.mark.parametrize(
    "content",
    [
        pytest.param(b"", id="an empty file exempts nothing"),
        pytest.param(
            b"# nothing yet\n", id="a file with no entry exempts nothing"
        ),
        pytest.param(b"exempt = []\n", id="an empty list exempts nothing"),
    ],
)
def test_a_list_with_no_entry_exempts_nothing(content):
    assert parse_exemptions(content, _CHECKS) == ()


@pytest.mark.parametrize(
    "content,want",
    [
        pytest.param(
            entry(why=None),
            "has no why in [[exempt]] entry 1.",
            id="an entry with no why is a mistake",
        ),
        pytest.param(
            entry(why="''"),
            "has no why in [[exempt]] entry 1.",
            id="an empty why is as missing",
        ),
        pytest.param(
            entry(why="'   '"),
            "has no why in [[exempt]] entry 1.",
            id="a why of only spaces is as missing",
        ),
        pytest.param(
            entry(why="1"),
            "has no why in [[exempt]] entry 1.",
            id="a why that is not a string is as missing",
        ),
        pytest.param(
            entry(path=None),
            "has no path in [[exempt]] entry 1.",
            id="an entry with no path is a mistake",
        ),
        pytest.param(
            entry(path="''"),
            "has no path in [[exempt]] entry 1.",
            id="an empty path is as missing",
        ),
        pytest.param(
            entry(path="1"),
            "has no path in [[exempt]] entry 1.",
            id="a path that is not a string is as missing",
        ),
        pytest.param(
            entry(checks=None),
            "has no checks in [[exempt]] entry 1.",
            id="an entry with no checks is a mistake",
        ),
        pytest.param(
            entry(checks="[]"),
            "has no checks in [[exempt]] entry 1.",
            id="empty checks are as missing",
        ),
        pytest.param(
            entry(checks="'size'"),
            "has checks that are not a list in [[exempt]] entry 1.",
            id="checks that are one string are a mistake",
        ),
        pytest.param(
            entry(checks="['size', 'sise']"),
            'has the unknown check "sise" in [[exempt]] entry 1.',
            id="an unknown check is named",
        ),
        pytest.param(
            entry(checks="[1]"),
            "has a check name that is not a string in [[exempt]] entry 1.",
            id="a check name that is not a string is a mistake",
        ),
        pytest.param(
            entry(extra="reason = 'x'\n"),
            'has the unknown key "reason" in [[exempt]] entry 1.',
            id="an extra key in an entry is named",
        ),
        pytest.param(
            entry() + "[[exmpt]]\n",
            'has the unknown key "exmpt".',
            id="another table beside the list is named",
        ),
        pytest.param(
            "exempt = 'a.md'\n",
            "has an exempt that is not a list of [[exempt]] tables.",
            id="exempt that is a string is a mistake",
        ),
        pytest.param(
            "[exempt]\npath = 'a.md'\n",
            "has an exempt that is not a list of [[exempt]] tables.",
            id="exempt as a single table is a mistake",
        ),
        pytest.param(
            "exempt = ['a.md']\n",
            "has [[exempt]] entry 1 that is not a table.",
            id="a list item that is not a table is a mistake",
        ),
    ],
)
def test_a_broken_list_names_its_mistake(content, want):
    with pytest.raises(BrokenList) as caught:
        parse_exemptions(content.encode(), _CHECKS)

    assert caught.value.mistakes == (want,)


def test_every_mistake_in_a_toml_file_is_named_at_once():
    content = (
        entry(path=None, checks="['sise', 'mardown']", extra="reason = 'x'\n")
        + entry()
        + entry(why=None)
        + "[[exmpt]]\n"
    )

    with pytest.raises(BrokenList) as caught:
        parse_exemptions(content.encode(), _CHECKS)

    assert caught.value.mistakes == (
        'has the unknown key "exmpt".',
        'has the unknown key "reason" in [[exempt]] entry 1.',
        "has no path in [[exempt]] entry 1.",
        'has the unknown check "sise" in [[exempt]] entry 1.',
        'has the unknown check "mardown" in [[exempt]] entry 1.',
        "has no why in [[exempt]] entry 3.",
    )


def test_a_file_that_is_not_toml_gets_the_parsers_one_error_with_its_line():
    content = b"[[exmpt]]\n[[exempt]]\nthis is not TOML\n"

    with pytest.raises(BrokenList) as caught:
        parse_exemptions(content, _CHECKS)

    [mistake] = caught.value.mistakes
    assert mistake.startswith("is not TOML: ")
    assert "line 3" in mistake


def test_a_file_that_is_not_utf_8_is_a_mistake():
    with pytest.raises(BrokenList) as caught:
        parse_exemptions(b"# caf\xe9\n", _CHECKS)

    assert caught.value.mistakes == ("is not UTF-8.",)
