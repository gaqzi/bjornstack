"""What bs-test says about each failed test, through bs_checks.suites.main.

The reports in tests/checks/reports/ are recorded from real runs of failing
samples with each tool's own JUnit output; only the samples' root is replaced
by @ROOT@, and the host name by "host". The others are written here, for the
cases no sample gives.
"""

import shutil
from dataclasses import dataclass
from pathlib import Path
from xml.sax.saxutils import escape, quoteattr

import pytest

from checks.repos import git, init, write
from checks.suite_runs import (
    FAILED,
    FLAKY,
    PASSED,
    SKIPPED,
    Outcome,
    clock_of,
    fmt,
    report,
    run,
    screen,
    suite,
)

pytestmark = pytest.mark.slow

REPORTS = Path(__file__).resolve().parent / "reports"


def recorded(name, root):
    """The recorded report name, as of a run in the project at root."""
    return (REPORTS / name).read_text().replace("@ROOT@", str(root))


def failure(text="", message="", tag="failure"):
    return f"<{tag} message={quoteattr(message)}>{escape(text)}</{tag}>"


def case(class_name, name, *results, file=""):
    at = f" file={quoteattr(file)}" if file else ""
    return (
        f"<testcase classname={quoteattr(class_name)} name={quoteattr(name)}"
        f"{at}>{''.join(results)}</testcase>\n"
    )


def junit(*cases):
    return (
        f"<testsuites><testsuite>\n{''.join(cases)}</testsuite></testsuites>\n"
    )


def go_failure(name, output=""):
    """A failure as gotestsum writes it for the test name that said output."""
    return failure(
        f"=== RUN   {name}\n{output}--- FAIL: {name} (0.00s)\n",
        message="Failed",
    )


def numbered(first, last):
    return [f"l{number}" for number in range(first, last + 1)]


def files(*names):
    for name in names:
        write(name, "\n")


def printed_lines(got):
    """The lines of stdout; a blank line of an error may keep its indent."""
    return [line.rstrip() for line in got.stdout.splitlines()]


def shown(capfd, *cases):
    """Run one suite reporting cases; return its line and what is under it."""
    suite("a", reports={"a.xml": junit(*cases)}, ends="exit 1")
    got, _ = run(capfd)
    return printed_lines(got)[2:-1]


def titles(lines):
    """The lines that name a failed test."""
    return [
        line
        for line in lines
        if line.startswith("  ") and not line.startswith("    ")
    ]


def test_the_whole_screen_of_a_run_with_failing_tests(capfd, project):
    files("order/total_test.go", "board/move_test.go")
    total = go_failure(
        "TestTotal", "    total_test.go:41: want 42.50, got 41.00\n"
    )
    moves = go_failure(
        "TestBoard/moves_a_card",
        "    move_test.go:88: want 3 cards, got 2\n",
    )
    passing = [case("example.com/shop/cart", f"Test{n}") for n in range(410)]
    suite("elm", reports={"elm.xml": report(*[PASSED] * 90)})
    suite(
        "go",
        reports={
            "go.xml": junit(
                case("example.com/shop/order", "TestTotal", total),
                case("example.com/shop/board", "TestBoard/moves_a_card", moves),
                *passing,
            )
        },
        ends="exit 1",
    )
    suite(
        "node",
        reports={"node.xml": report(SKIPPED, SKIPPED, SKIPPED, FLAKY)},
    )

    got, _ = run(capfd, clock=clock_of(1200, 6800, 9400, 8100))

    assert got == Outcome(
        1,
        screen(
            "script/fmt: ok (1.2 s)",
            "elm: ok (6.8 s)",
            "go: FAILED (9.4 s), 2 of 412 tests failed",
            "",
            "  example.com/shop/order TestTotal   order/total_test.go:41",
            "    total_test.go:41: want 42.50, got 41.00",
            "",
            "  example.com/shop/board TestBoard/moves_a_card"
            "   board/move_test.go:88",
            "    move_test.go:88: want 3 cards, got 2",
            "",
            "node: ok (8.1 s), 3 skipped, 1 flaky",
            "script/test: failed: go; full output in LOG",
        ),
        "",
    )


PYTEST = (
    "1 of 2 tests failed",
    "",
    "  tests.test_cart test_total   tests/test_cart.py:14",
    "    assert 41 == 42",
    "     +  where 41 = total([20, 21])",
    "    def test_total():",
    "    >       assert total(PRICES) == 42",
    "    E       assert 41 == 42",
    "    E        +  where 41 = total([20, 21])",
    "",
    "    tests/test_cart.py:14: AssertionError",
    "",
)

# The parent TestBoard failed only through its subtest.
GOTESTSUM = (
    "2 of 3 tests failed",
    "",
    "  example.com/shop/board TestBoard/moves_a_card   board/move_test.go:88",
    "    move_test.go:88: want 3 cards, got 2",
    "",
    "  example.com/shop/order TestTotal   order/total_test.go:41",
    "    total_test.go:41: want 42.50, got 41.00",
    "",
)

NODE = (
    "2 of 3 tests failed",
    "",
    "  a cart total   cart.test.ts:9",
    "    Error [ERR_TEST_FAILURE]: Expected values to be strictly equal:",
    "",
    "    41 !== 42",
    "",
    "        at new Promise (<anonymous>)",
    "        at Array.map (<anonymous>) {",
    "      code: 'ERR_TEST_FAILURE',",
    "      failureType: 'testCodeFailure',",
    "      cause: AssertionError [ERR_ASSERTION]: Expected values to be"
    " strictly equal:",
    "",
    "    ... 10 lines cut; all of it in LOG",
    "          at node:internal/per_context/primordials:504:9",
    "          at Array.map (<anonymous>) {",
    "        generatedMessage: true,",
    "        code: 'ERR_ASSERTION',",
    "        actual: 41,",
    "        expected: 42,",
    "        operator: 'strictEqual',",
    "        diff: 'simple'",
    "      }",
    "    }",
    "",
    "  a cart times out   cart.test.ts",
    "    [Error [ERR_TEST_FAILURE]: test timed out after 10ms]"
    " { code: 'ERR_TEST_FAILURE', failureType: 'testTimeoutFailure',"
    " cause: 'test timed out after 10ms' }",
    "",
)

PLAYWRIGHT = (
    "1 of 1 tests failed",
    "",
    "  cart.spec.ts a cart › total   e2e/cart.spec.ts:4",
    "    cart.spec.ts:4:7 › a cart › total " + "─" * 64,
    "",
    "      Error: expect(received).toBe(expected) // Object.is equality",
    "",
    "      Expected: 42",
    "      Received: 41",
    "",
    "        3 | test.describe('a cart', () => {",
    "        4 |   test('total', () => {",
    "      > 5 |     expect(20 + 21).toBe(42);",
    "          |                     ^",
    "        6 |   });",
    "        7 | });",
    "        8 |",
    "          at @ROOT@/e2e/cart.spec.ts:5:21",
    "",
    "      Error Context: ../test-results/cart-a-cart-total/error-context.md",
    "",
)

ELM = (
    "1 of 2 tests failed",
    "",
    "  CartTest a cart total",
    "    42",
    "",
    "    was not equal to",
    "",
    "    41",
    "",
)

# gotestsum writes the escape character as U+FFFD and pytest as #x1B.
GOTESTSUM_COLOUR = (
    "1 of 1 tests failed",
    "",
    "  example.com/c TestColour",
    "    c_test.go:6: red",
    "",
)

PYTEST_COLOUR = (
    "1 of 1 tests failed",
    "",
    "  test_c test_colour",
    "    def test_colour():",
    '    >       raise AssertionError("\\x1b[31mred\\x1b[0m")',
    "    E       AssertionError: red",
    "",
    "    test_c.py:2: AssertionError",
    "",
)

# node writes the escape and bell characters into its XML as they are.
NODE_COLOUR = (
    "1 of 1 tests failed",
    "",
    "  test colour",
    "    [Error [ERR_TEST_FAILURE]: red and a bell\\x07]"
    " { code: 'ERR_TEST_FAILURE', failureType: 'testCodeFailure',"
    " cause: '\\x1B[31mred\\x1B[0m and a bell\\x07' }",
    "",
)


@pytest.mark.parametrize(
    "name,expected",
    [
        ("pytest.xml", PYTEST),
        ("gotestsum.xml", GOTESTSUM),
        ("node.xml", NODE),
        ("playwright.xml", PLAYWRIGHT),
        ("elm-test.xml", ELM),
        ("gotestsum-colour.xml", GOTESTSUM_COLOUR),
        ("pytest-colour.xml", PYTEST_COLOUR),
        ("node-colour.xml", NODE_COLOUR),
    ],
    ids=[
        "pytest shows its message, its text and the place",
        "gotestsum shows its output without markers and finds the folder",
        "node shows a long error cut, and only the file of a timeout",
        "Playwright's bare file name is found in the project",
        "elm-test shows its text and no place",
        "colour codes from gotestsum are dropped",
        "colour codes from pytest are dropped",
        "a report of node with colour codes and a bell is read",
    ],
)
def test_the_failed_tests_of_a_recorded_report(name, expected, capfd, project):
    files(
        "order/total_test.go",
        "board/move_test.go",
        "tests/test_cart.py",
        "cart.test.ts",
        "e2e/cart.spec.ts",
        "web/tests/CartTest.elm",
    )
    suite("a", reports={name: recorded(name, project)}, ends="exit 1")

    got, _ = run(capfd)

    count, *under = [line.replace("@ROOT@", str(project)) for line in expected]
    assert printed_lines(got)[2:-1] == [f"a: FAILED (1.2 s), {count}", *under]


@dataclass(frozen=True)
class Place:
    files: tuple[str, ...]
    class_name: str
    name: str
    error: str
    file: str
    shown: str


@pytest.mark.parametrize(
    "given",
    [
        Place(
            files=("tests/test_cart.py",),
            class_name="tests.test_cart",
            name="test_import",
            error="/nix/store/python/importlib.py:88: ImportError",
            file="",
            shown="  tests.test_cart test_import",
        ),
        Place(
            files=("cart.test.ts", "web/cart.test.ts"),
            class_name="a cart",
            name="total",
            error="at @ROOT@/web/cart.test.ts:9:3",
            file="",
            shown="  a cart total   web/cart.test.ts:9",
        ),
        Place(
            files=("web/cart.test.ts",),
            class_name="a cart",
            name="total",
            error="at /elsewhere/web/cart.test.ts:9:3",
            file="",
            shown="  a cart total",
        ),
        Place(
            files=(
                "script/source-drift.d/internal/drift/drift_test.go",
                "script/source-drift.d/internal/test/drift_test.go",
            ),
            class_name="github.com/gaqzi/bjornstack/script/source-drift"
            "/internal/drift",
            name="TestX",
            error="drift_test.go:4: boom",
            file="",
            shown="  github.com/gaqzi/bjornstack/script/source-drift"
            "/internal/drift TestX"
            "   script/source-drift.d/internal/drift/drift_test.go:4",
        ),
        Place(
            files=("src/order/total_test.go", "total_test.go"),
            class_name="example.com/shop/order",
            name="TestX",
            error="total_test.go:4: boom",
            file="",
            shown="  example.com/shop/order TestX   src/order/total_test.go:4",
        ),
        Place(
            files=("order/total_test.go", "shop/order/total_test.go"),
            class_name="example.com/shop/order",
            name="TestX",
            error="total_test.go:4: boom",
            file="",
            shown="  example.com/shop/order TestX   shop/order/total_test.go:4",
        ),
        Place(
            files=(
                "total_test.go",
                "a/order/total_test.go",
                "b/order/total_test.go",
            ),
            class_name="example.com/shop/order",
            name="TestX",
            error="total_test.go:4: boom",
            file="",
            shown="  example.com/shop/order TestX",
        ),
        Place(
            files=("order/total_test.go", "x/total_test.go"),
            class_name="example.com/preorder",
            name="TestX",
            error="total_test.go:4: boom",
            file="",
            shown="  example.com/preorder TestX",
        ),
        Place(
            files=("total_test.go", "x/total_test.go"),
            class_name="example.com/shop/order",
            name="TestX",
            error="total_test.go:4: boom",
            file="",
            shown="  example.com/shop/order TestX   total_test.go:4",
        ),
        Place(
            files=("tests/test_a.py", "sub/tests/test_a.py"),
            class_name="tests.test_a",
            name="test_x",
            error="tests/test_a.py:7: boom",
            file="",
            shown="  tests.test_a test_x   tests/test_a.py:7",
        ),
        Place(
            files=("web/src/cart.ts",),
            class_name="a cart",
            name="total",
            error="src/cart.ts:2:1 boom",
            file="",
            shown="  a cart total   web/src/cart.ts:2",
        ),
        Place(
            files=("web/cart.test.ts", "web/shopping-cart.test.ts"),
            class_name="a cart",
            name="total",
            error="cart.test.ts:2:1 boom",
            file="",
            shown="  a cart total   web/cart.test.ts:2",
        ),
        Place(
            files=("web/shopping-cart.test.ts",),
            class_name="a cart",
            name="total",
            error="cart.test.ts:2:1 boom",
            file="",
            shown="  a cart total",
        ),
        Place(
            files=("tests/test_a.py", "tests/test_b.py"),
            class_name="",
            name="test_x",
            error="/nix/store/x.py:1\ntests/test_a.py:7\ntests/test_b.py:9",
            file="tests/test_b.py",
            shown="  test_x   tests/test_a.py:7",
        ),
        Place(
            files=("tests/test_a.py",),
            class_name="tests.test_a",
            name="test_x",
            error="\n".join(
                [*numbered(1, 14), "tests/test_a.py:7", *numbered(16, 30)]
            ),
            file="",
            shown="  tests.test_a test_x   tests/test_a.py:7",
        ),
        Place(
            files=("web/cart.test.ts",),
            class_name="a cart",
            name="total",
            error="boom",
            file="cart.test.ts",
            shown="  a cart total   web/cart.test.ts",
        ),
        Place(
            files=("web/cart.test.ts",),
            class_name="a cart",
            name="total",
            error="boom",
            file="/elsewhere/cart.test.ts",
            shown="  a cart total",
        ),
        Place(
            files=("My Tests/x.py", "a/Tests/x.py"),
            class_name="a cart",
            name="total",
            error="My Tests/x.py:3: boom",
            file="",
            shown="  a cart total   My Tests/x.py:3",
        ),
        Place(
            files=("My Tests/x.py", "a/Tests/x.py"),
            class_name="a cart",
            name="total",
            error="@ROOT@/My Tests/x.py:3:1: boom",
            file="",
            shown="  a cart total   My Tests/x.py:3",
        ),
        Place(
            files=("a/x.py",),
            class_name="a cart",
            name="total",
            error="./a/x.py:3: boom",
            file="",
            shown="  a cart total   a/x.py:3",
        ),
        Place(
            files=("My Tests/x.ts",),
            class_name="a cart",
            name="total",
            error="file://@ROOT@/My%20Tests/x.ts:3:1",
            file="",
            shown="  a cart total   My Tests/x.ts:3",
        ),
        Place(
            files=("it's/x.py", "a/s/x.py"),
            class_name="a cart",
            name="total",
            error="it's/x.py:3: boom",
            file="",
            shown="  a cart total   it's/x.py:3",
        ),
        Place(
            files=("my,Tests/x.py", "a/Tests/x.py"),
            class_name="a cart",
            name="total",
            error="my,Tests/x.py:3: boom",
            file="",
            shown="  a cart total   my,Tests/x.py:3",
        ),
        Place(
            files=("my=Tests/x.py", "a/Tests/x.py"),
            class_name="a cart",
            name="total",
            error="my=Tests/x.py:3: boom",
            file="",
            shown="  a cart total   my=Tests/x.py:3",
        ),
        Place(
            files=("web/My Tests/x.py", "a/Tests/x.py"),
            class_name="a cart",
            name="total",
            error="My Tests/x.py:3: boom",
            file="",
            shown="  a cart total   web/My Tests/x.py:3",
        ),
        Place(
            files=("a/Tests/x.py",),
            class_name="a cart",
            name="total",
            error="/elsewhere/My Tests/x.py:3: boom",
            file="",
            shown="  a cart total",
        ),
        Place(
            files=("My Tests/x.py", "a/Tests/x.py"),
            class_name="a cart",
            name="total",
            error="/elsewhere/My Tests/x.py:3: boom",
            file="",
            shown="  a cart total",
        ),
        Place(
            files=("a/Tests/x.py",),
            class_name="a cart",
            name="total",
            error="../My Tests/x.py:3: boom",
            file="",
            shown="  a cart total",
        ),
        Place(
            files=("web/x.py",),
            class_name="a cart",
            name="total",
            error="at x.py:3",
            file="",
            shown="  a cart total   web/x.py:3",
        ),
        Place(
            files=("web/x.py",),
            class_name="a cart",
            name="total",
            error='File "x.py:3"',
            file="",
            shown="  a cart total   web/x.py:3",
        ),
        Place(
            files=("web/x.py",),
            class_name="a cart",
            name="total",
            error="/nix/store/a.py:1 called from x.py:3",
            file="",
            shown="  a cart total   web/x.py:3",
        ),
        Place(
            files=("web/x.py",),
            class_name="a cart",
            name="total",
            error="exit:1web/x.py:3",
            file="",
            shown="  a cart total   web/x.py:3",
        ),
        Place(
            files=("cart.test.ts",),
            class_name="a cart",
            name="total",
            error="seefile://@ROOT@/cart.test.ts:9:3",
            file="",
            shown="  a cart total   cart.test.ts:9",
        ),
    ],
    ids=[
        "a path outside the project is no place",
        "an absolute path in the root is shown from the root",
        "an absolute path outside the root is no place",
        "the file sharing the most folders with the class name wins",
        "a file sharing the class name's last folder wins over one at root",
        "two folders in common beat one",
        "a tie in folders matches no file, by a later rule either",
        "folder names are compared whole",
        "a file sharing no folder can still be a path from the root",
        "a path from the root beats a longer path that ends with it",
        "a path with folders matches the one file that ends with it",
        "a file name matches whole path parts",
        "a file name never matches part of a name",
        "the first path and line of a project file is the place",
        "the place is found in lines that are cut",
        "without a line in the error the file attribute gives the file",
        "a file attribute of no project file is not shown",
        "a path with a space is read whole, not from the space on",
        "an absolute path in the root with a space below it is read whole",
        "a path that starts with ./ is from the root",
        "a space written as %20 in a file address is read as a space",
        "a path holding a quote is not cut at it",
        "a path holding a comma is not cut at it",
        "a path holding an equals sign is not cut at it",
        "a partial path with a space matches the file that ends with all of it",
        "a path outside the root with a space is not matched from its end",
        "nor is it matched as the project path that it ends with",
        "a relative path out of the project is not matched from its end",
        "a path after the word at is found",
        "a path inside quotes is found",
        "a path after an outside one and ordinary words is found",
        "a path straight after another path's line number is found",
        "a file address with characters stuck in front of it is found",
    ],
)
def test_the_place_of_a_failed_test(given, capfd, project):
    files(*given.files)
    error = given.error.replace("@ROOT@", str(project))

    lines = shown(
        capfd,
        case(given.class_name, given.name, failure(error), file=given.file),
    )

    assert titles(lines) == [given.shown]


@pytest.mark.parametrize(
    "before",
    ["at ", "("],
    ids=[
        "an absolute path in a root with a space is the place",
        "it is the place with a bracket stuck in front of it",
    ],
)
def test_an_absolute_path_in_a_root_with_a_space_is_the_place(
    before, capfd, tmp_path, monkeypatch
):
    root = tmp_path / "My Projects"
    root.mkdir()
    monkeypatch.chdir(root)
    init("main")
    fmt()
    files("web/cart.test.ts")

    lines = shown(
        capfd,
        case(
            "a cart", "total", failure(f"{before}{root}/web/cart.test.ts:9:3")
        ),
    )

    assert titles(lines) == ["  a cart total   web/cart.test.ts:9"]


def test_a_file_name_two_folders_share_is_not_guessed(capfd, project):
    files("a/x_test.go", "b/x_test.go")

    lines = shown(
        capfd,
        case(
            "example.com/shop/c",
            "TestX",
            go_failure("TestX", "    x_test.go:5: boom\n"),
        ),
    )

    assert lines[1:] == [
        "",
        "  example.com/shop/c TestX",
        "    x_test.go:5: boom",
        "",
    ]


@pytest.mark.parametrize(
    "ignore,add,title",
    [
        ("web/\n", (), "  a cart total"),
        (
            "web/\n",
            ("web/cart.test.ts",),
            "  a cart total   web/cart.test.ts:2",
        ),
    ],
    ids=[
        "a file git ignores is no file of the project",
        "a tracked file is one although git would ignore it",
    ],
)
def test_the_files_of_a_project_are_the_ones_git_knows_or_would_add(
    ignore, add, title, capfd, project
):
    files("web/cart.test.ts")
    write(".gitignore", ignore)
    git("add", "-f", "--", *add)

    lines = shown(
        capfd, case("a cart", "total", failure("web/cart.test.ts:2: boom"))
    )

    assert titles(lines) == [title]


@pytest.mark.parametrize(
    "results,expected",
    [
        (failure("trace", message="boom"), ["boom", "trace"]),
        (failure("E boom\ntrace", message="boom"), ["E boom", "trace"]),
        (failure(message="boom"), ["boom"]),
        (
            failure("one", message="first")
            + failure("two", message="second", tag="error"),
            ["first", "one", "second", "two"],
        ),
        (
            failure(
                "=== RUN   T\n=== PAUSE T\n=== CONT  T\n    a: 1\n"
                "=== NAME  T\n        more\n--- FAIL: T (0.00s)\n",
                message="Failed",
            ),
            ["a: 1", "    more"],
        ),
        (
            failure("=== RUN   T\n--- FAIL: T", message="boom"),
            ["boom", "=== RUN   T", "--- FAIL: T"],
        ),
        (failure("\n  \n  one\n\n    two\n \n\n"), ["one", "", "  two"]),
        (failure(), ["(no error text)"]),
        (failure(message="Failed"), ["(no error text)"]),
        (failure("x" * 200), ["x" * 200]),
        (failure("x" * 201), ["x" * 200 + "..."]),
        (
            failure("x" * 199 + "\u200by"),
            ["x" * 199 + "\\u200b..."],
        ),
        (failure("a\tb\x7fc\u200bd"), ["a\tb\\x7fc\\u200bd"]),
        (failure("\n".join(numbered(1, 20))), numbered(1, 20)),
        (
            failure("\n".join(numbered(1, 21))),
            [
                *numbered(1, 10),
                "... 1 lines cut; all of it in LOG",
                *numbered(12, 21),
            ],
        ),
        (
            failure("\n".join(numbered(1, 45))),
            [
                *numbered(1, 10),
                "... 25 lines cut; all of it in LOG",
                *numbered(36, 45),
            ],
        ),
    ],
    ids=[
        "the message comes before the text",
        "a message the text holds is left out",
        "a message with no text is the error",
        "each failure and error element gives its message and text",
        "gotestsum's Failed and go's marker lines go, shared indent too",
        "marker lines stay when the message is not Failed",
        "blank lines at the ends and the shared indent go",
        "an element with nothing has no error text",
        "gotestsum's Failed alone is no error text",
        "a line of 200 characters is whole",
        "a line of 201 characters is cut after 200",
        "a line is cut before it is escaped",
        "what is not printable is escaped and a tab is kept",
        "20 lines are shown whole",
        "21 lines keep the first and last 10",
        "45 lines say how many were cut",
    ],
)
def test_the_error_shown_under_a_failed_test(results, expected, capfd, project):
    lines = shown(capfd, case("shop", "test_x", results))

    assert lines[1:] == [
        "",
        "  shop test_x",
        *[f"    {line}".rstrip() for line in expected],
        "",
    ]


def test_a_tests_name_is_shown_escaped_with_its_tabs(capfd, project):
    lines = shown(capfd, case("sh\u200bop", "moves\ta\ncard", failure("boom")))

    assert titles(lines) == ["  sh\\u200bop moves\ta\\ncard"]


def parent():
    """A Go test that failed with no more than go test's marker lines."""
    return case("shop", "TestTotal", go_failure("TestTotal"))


def empty(class_name="shop"):
    return case(
        class_name,
        "TestTotal/empty",
        go_failure("TestTotal/empty", "    total_test.go:30: got 1, want 0\n"),
    )


@pytest.mark.parametrize(
    "cases,count,named",
    [
        (
            (parent(), empty(), case("shop", "TestOther")),
            "1 of 2",
            ["  shop TestTotal/empty"],
        ),
        (
            (
                case(
                    "shop",
                    "TestTotal",
                    go_failure("TestTotal", "    total_test.go:9: boom\n"),
                ),
                empty(),
            ),
            "2 of 2",
            ["  shop TestTotal", "  shop TestTotal/empty"],
        ),
        (
            (parent(), case("shop", "TestTotal/empty")),
            "1 of 2",
            ["  shop TestTotal"],
        ),
        (
            (parent(), empty("cart")),
            "2 of 2",
            ["  shop TestTotal", "  cart TestTotal/empty"],
        ),
        (
            (
                parent(),
                case("shop", "TestTotals", failure("boom")),
            ),
            "2 of 2",
            ["  shop TestTotal", "  shop TestTotals"],
        ),
        (
            (
                parent(),
                case("shop", "TestTotal/empty", go_failure("TestTotal/empty")),
                case("shop", "TestTotal/empty/cart", failure("boom")),
            ),
            "1 of 1",
            ["  shop TestTotal/empty/cart"],
        ),
    ],
    ids=[
        "a parent that failed only through its subtest is left out",
        "a parent with an error of its own is shown",
        "a parent whose subtests passed is shown",
        "a subtest of another class leaves the parent shown",
        "a name that only starts the same is no subtest",
        "parents at every level are left out",
    ],
)
def test_a_go_parent_that_says_nothing_is_neither_shown_nor_counted(
    cases, count, named, capfd, project
):
    lines = shown(capfd, *cases)

    assert (lines[0], titles(lines)) == (
        f"a: FAILED (1.2 s), {count} tests failed",
        named,
    )


def test_failed_tests_are_in_report_order_and_reports_in_name_order(
    capfd, project
):
    later = junit(case("shop", "beta", failure("boom")))
    first = junit(
        case("shop", "zeta", failure("boom")),
        case("shop", "alpha", failure("boom")),
    )
    suite("a", reports={"b.xml": later, "a.xml": first}, ends="exit 1")

    got, _ = run(capfd)

    assert titles(printed_lines(got)) == [
        "  shop zeta",
        "  shop alpha",
        "  shop beta",
    ]


def logged(log, name):
    """The lines of the log under name's heading, without their indent."""
    under = log.read_text().split(f"== {name}\n")[1].split("\n== ")[0]
    return "\n".join(line.strip() for line in under.splitlines())


def test_the_log_holds_the_whole_error_of_each_failed_test_under_its_suite(
    capfd, project
):
    long_error = "\n".join(numbered(1, 45))
    long_line = "x" * 250
    fmt("echo formatting")
    for name, error in (("a", long_error), ("b", long_line)):
        suite(
            name,
            body=f"echo {name} ran",
            reports={
                f"{name}.xml": junit(case("shop", "test_x", failure(error)))
            },
            ends="exit 1",
        )

    _, log = run(capfd)

    a, b = logged(log, "a"), logged(log, "b")
    assert (
        a.startswith("a ran\n"),
        long_error in a,
        long_line in a,
        b.startswith("b ran\n"),
        long_line in b,
        long_error in b,
    ) == (True, True, False, True, True, False)


def test_when_git_cannot_list_the_files_the_run_says_why(capfd, project):
    shutil.rmtree(".git")
    suite("go", reports={"go.xml": report(FAILED)}, ends="exit 1")

    got, _ = run(capfd)

    assert (
        got.status,
        got.stdout,
        [
            (
                line.startswith("Error: git ls-files "),
                "not a git repository" in line,
            )
            for line in got.stderr.splitlines()
        ],
    ) == (
        1,
        screen(
            "script/fmt: ok (1.2 s)",
            "go: FAILED (1.2 s), 1 of 1 tests failed",
            "",
            "  shop test_0",
            "    boom",
            "",
            "script/test: failed: go; full output in LOG",
        ),
        [(True, True)],
    )
