"""The release's script/fmt dispatch and markdown formatter, black-box.

The formatter release's script/fmt in a real git repo. The dispatcher cases
use fake formatters that answer `file-types` and record their argv, so what
each formatter was given is read from that record. The markdown cases use
the release's script/fmt.d/markdown with the real uvx and mdformat (network
on first use), so every case is slow. Only what no other release test proves
is here: see test_release_fmt_fake_uvx_blackbox.py and
contract/test_release_fmt_real_uvx.py. The file is small because the rules
are /bin/sh glue over git and mdformat: the happy path is the first dispatch
case, the worst blast radius (a formatter fails) is its own case, and the
rest are rows of the match and selection tables.
"""

import os
import subprocess
from dataclasses import dataclass

import pytest

from project_setup import a
from project_setup.a.fmt_repo import FMT_CALLS

pytestmark = pytest.mark.slow

MD = "md markdown MD"


@dataclass(frozen=True)
class Call:
    formatter: str
    mode: str
    files: tuple


@dataclass(frozen=True)
class Dispatch:
    exit_code: int
    calls: tuple


@dataclass(frozen=True)
class Markdown:
    exit_code: int
    files: dict
    errors: str


def env_for(*, ci):
    env = {k: v for k, v in os.environ.items() if k != "CI"}
    if ci:
        env["CI"] = "true"
    return env


def run(builder, tmp_path, *args, ci=False):
    root = tmp_path / "repo"
    builder.build(root)
    done = subprocess.run(
        ["sh", "script/fmt", *args],
        cwd=root,
        env=env_for(ci=ci),
        stdin=subprocess.DEVNULL,
        capture_output=True,
        text=True,
        check=False,
    )
    return root, done


def recorded(tmp_path):
    log = tmp_path / FMT_CALLS
    lines = log.read_text().splitlines() if log.exists() else []
    calls = []
    for line in lines:
        name, mode, *rest = line.split()
        if rest[:1] == ["--check"]:
            mode, rest = "fmt --check", rest[1:]
        calls.append(Call(name, mode, tuple(sorted(rest))))
    return tuple(calls)


def dispatch(builder, tmp_path, *args, ci=False):
    _, done = run(builder, tmp_path, *args, ci=ci)
    return Dispatch(done.returncode, recorded(tmp_path))


def fakes():
    return a.fmt_repo()


def test_each_formatter_is_given_the_files_it_supports_in_name_order(tmp_path):
    builder = (
        fakes()
        .with_fake_formatter("markdown", MD)
        .with_fake_formatter("python", "*")
        .with_file("a.md", "# A\n")
    )

    got = dispatch(builder, tmp_path)

    assert got == Dispatch(
        0, (Call("markdown", "fmt", ("a.md",)), Call("python", "fmt", ()))
    )


@pytest.mark.parametrize(
    ("types", "path", "given"),
    [
        pytest.param(MD, "a.MD", True, id="a name ending in .MD"),
        pytest.param(MD, "a.Md", False, id="a different case does not match"),
        pytest.param(MD, "amd", False, id="a name with no dot does not match"),
        pytest.param("d.ts", "x.d.ts", True, id="a type holding a dot matches"),
        pytest.param("d.ts", "x.ts", False, id="a longer type needs its whole name"),
        pytest.param(
            MD,
            "workflow/skills/x/evals/files/a.md",
            False,
            id="an eval fixture is never given",
        ),
    ],
)
def test_a_file_matches_a_type_when_its_name_ends_in_dot_type(
    tmp_path, types, path, given
):
    builder = fakes().with_fake_formatter("fmt1", types).with_file(path, "x\n")

    got = dispatch(builder, tmp_path)

    expected = (Call("fmt1", "fmt", (path,)),) if given else ()
    assert got == Dispatch(0, expected)


def test_by_default_only_staged_unstaged_and_untracked_files_are_given(tmp_path):
    builder = (
        fakes()
        .with_fake_formatter("markdown", MD)
        .with_staged("c.md", "# C\n")
        .with_unstaged("d.md", "# D\n")
        .with_file("e.md", "# E\n")
        .with_ignored("f.md", "# F\n")
        .with_tracked("g.md", "# G\n")
    )

    got = dispatch(builder, tmp_path)

    assert got == Dispatch(0, (Call("markdown", "fmt", ("c.md", "d.md", "e.md")),))


def test_a_formatter_with_no_matching_file_is_not_run(tmp_path):
    builder = fakes().with_fake_formatter("markdown", MD).with_file("b.py", "x = 1\n")

    got = dispatch(builder, tmp_path)

    assert got == Dispatch(0, ())


def test_a_changed_file_that_no_longer_exists_is_given_to_no_formatter(tmp_path):
    builder = (
        fakes()
        .with_fake_formatter("markdown", MD)
        .with_file("a.md", "# A\n")
        .with_deleted("gone.md")
    )

    got = dispatch(builder, tmp_path)

    assert got == Dispatch(0, (Call("markdown", "fmt", ("a.md",)),))


def test_a_failing_formatter_does_not_stop_the_others_and_fails_the_run(tmp_path):
    builder = (
        fakes()
        .with_fake_formatter("markdown", MD, exits=1)
        .with_fake_formatter("python", "*")
        .with_file("a.md", "# A\n")
    )

    got = dispatch(builder, tmp_path)

    assert got == Dispatch(
        1, (Call("markdown", "fmt", ("a.md",)), Call("python", "fmt", ()))
    )


def markdown(builder, tmp_path, *args, ci=False):
    root, done = run(builder, tmp_path, *args, ci=ci)
    return Markdown(
        exit_code=done.returncode,
        files={path: (root / path).read_text() for path in builder.files()},
        errors=" ".join(
            " ".join(done.stdout.split() + done.stderr.split()).split("Error:")[1:]
        ),
    )


def md_repo():
    return a.fmt_repo().with_release_markdown()


PROSE = (
    "The quick brown fox jumps over the lazy dog while the five boxing "
    "wizards jump quickly ok."
)
WRAPPED = (
    "The quick brown fox jumps over the lazy dog while the five boxing\n"
    "wizards jump quickly ok.\n"
)


def test_backticked_identifiers_gain_no_backslash(tmp_path):
    text = "# T\n\nUse `GIT_` and `agents/*.md` here.\n"

    got = markdown(md_repo().with_file("a.md", text), tmp_path)

    assert got == Markdown(0, {"a.md": text}, "")


FENCE_LINE = "word " * 17 + "end"
CELL = "y" * 85
URL = "https://example.com/" + "p/" * 40
URL_IN = f"See the full reference for every option and flag at {URL} and then read the notes that follow it so you know how to use it well.\n"
URL_OUT = (
    "See the full reference for every option and flag at\n"
    f"{URL}\n"
    "and then read the notes that follow it so you know how to use it well.\n"
)
FRONT = f"---\ntitle: {'w' * 90}\n---\n\n# T\n"
TABLE_IN = f"| a | b |\n|---|---|\n| {CELL} | x |\n"
TABLE_OUT = f"| a{' ' * 84} | b   |\n| {'-' * 85} | --- |\n| {CELL} | x   |\n"


@pytest.mark.parametrize(
    ("text", "formatted"),
    [
        pytest.param(
            f"```\n{FENCE_LINE}\n```\n",
            f"```\n{FENCE_LINE}\n```\n",
            id="fence body of spaced words",
        ),
        pytest.param(TABLE_IN, TABLE_OUT, id="table row, only padding changes"),
        pytest.param(FRONT, FRONT, id="front matter"),
        pytest.param(URL_IN, URL_OUT, id="URL stays whole on its own line"),
    ],
)
def test_unbreakable_content_is_not_wrapped(tmp_path, text, formatted):
    got = markdown(md_repo().with_file("a.md", text), tmp_path)

    assert got == Markdown(0, {"a.md": formatted}, "")


def formatter(builder, tmp_path, *args):
    root = tmp_path / "repo"
    builder.build(root)
    return root, subprocess.run(
        ["sh", f"script/fmt.d/{args[0]}", *args[1:]],
        cwd=root,
        env=env_for(ci=False),
        stdin=subprocess.DEVNULL,
        capture_output=True,
        text=True,
        check=False,
    )


def test_the_markdown_formatter_drops_decisions_and_eval_fixtures_it_is_given(
    tmp_path,
):
    fixture = "workflow/skills/demo/evals/files/a.md"
    builder = (
        md_repo()
        .with_file("docs/decisions.md", "#  D\n")
        .with_file(fixture, "#  E\n")
        .with_file("b.md", "#  B\n")
    )

    root, done = formatter(
        builder, tmp_path, "markdown", "fmt", "docs/decisions.md", fixture, "b.md"
    )

    files = {path: (root / path).read_text() for path in builder.files()}
    assert (done.returncode, files) == (
        0,
        {"docs/decisions.md": "#  D\n", fixture: "#  E\n", "b.md": "# B\n"},
    )


OPEN = "<!-- workflow:project-setup -->"
CLOSE = "<!-- /workflow:project-setup -->"
INNER = f"#  Setup\n\n*   an item\n\n{PROSE}\n"
BLOCK = f"{OPEN}\n\n{INNER}\n{CLOSE}"
WITH_BLOCK = f"# T\n\n{PROSE}\n\n{BLOCK}\n\n{PROSE}\n"
OUTSIDE_FORMATTED = f"# T\n\n{WRAPPED}\n{BLOCK}\n\n{WRAPPED}"
ONLY_BLOCK_UNFORMATTED = f"# T\n\n{BLOCK}\n"


def test_a_managed_block_is_left_as_it_is_and_the_text_around_it_is_wrapped(
    tmp_path,
):
    got = markdown(md_repo().with_file("a.md", WITH_BLOCK), tmp_path)

    assert got == Markdown(0, {"a.md": OUTSIDE_FORMATTED}, "")


def test_ci_passes_a_file_whose_only_unformatted_text_is_in_a_managed_block(
    tmp_path,
):
    builder = md_repo().with_tracked("a.md", ONLY_BLOCK_UNFORMATTED)

    got = markdown(builder, tmp_path, ci=True)

    assert got == Markdown(0, {"a.md": ONLY_BLOCK_UNFORMATTED}, "")


def test_ci_fails_a_file_with_unformatted_text_outside_a_managed_block(tmp_path):
    text = f"# T\n\n{PROSE}\n\n{OPEN}\n\n# Setup\n\n{CLOSE}\n"
    builder = md_repo().with_tracked("a.md", text)

    got = markdown(builder, tmp_path, ci=True)

    assert (got.exit_code, got.files) == (1, {"a.md": text})
    assert 'File "a.md" is not formatted.' in got.errors


def test_an_opening_marker_with_no_closing_marker_fails_and_changes_nothing(
    tmp_path,
):
    text = f"# T\n\n{PROSE}\n\n{OPEN}\n\n{INNER}"

    got = markdown(md_repo().with_file("a.md", text), tmp_path)

    assert (got.exit_code, got.files) == (1, {"a.md": text})


def test_a_closing_marker_with_no_opening_marker_fails_and_changes_nothing(
    tmp_path,
):
    text = f"#  T\n\n{CLOSE}\n"

    got = markdown(md_repo().with_file("a.md", text), tmp_path)

    assert (got.exit_code, got.files) == (1, {"a.md": text})


@pytest.mark.parametrize(
    "text",
    [
        pytest.param(f"#  T\n\n{CLOSE}\n\n{OPEN}\nx\n{CLOSE}\n", id="stray close"),
        pytest.param(f"#  T\n\n{OPEN}\n{OPEN}\nx\n{CLOSE}\n", id="nested open"),
    ],
)
def test_a_misplaced_marker_fails_and_changes_nothing(tmp_path, text):
    got = markdown(md_repo().with_file("a.md", text), tmp_path)

    assert (got.exit_code, got.files) == (1, {"a.md": text})


LONG = "word " * 40 + "end\n"


@pytest.mark.parametrize(
    "name",
    [
        pytest.param("c.md", id="a plain name"),
        pytest.param("a[b].md", id="a name that is also a glob"),
    ],
)
def test_ci_fails_an_unformatted_file_whatever_its_name(tmp_path, name):
    builder = md_repo().with_tracked("ab.md", "# T\n").with_tracked(name, LONG)

    got = markdown(builder, tmp_path, ci=True)

    assert got.exit_code == 1
    assert got.files[name] == LONG
    assert f'File "{name}" is not formatted.' in got.errors


def test_a_file_named_like_an_awk_assignment_keeps_its_managed_block(tmp_path):
    builder = md_repo().with_file("k=v.md", WITH_BLOCK)

    got = markdown(builder, tmp_path)

    assert got == Markdown(0, {"k=v.md": OUTSIDE_FORMATTED}, "")


def test_a_file_named_like_an_option_is_formatted_as_a_file(tmp_path):
    builder = md_repo().with_file("-x.md", "#  T\n").with_file("-y.md", WITH_BLOCK)

    got = markdown(builder, tmp_path)

    assert got == Markdown(0, {"-x.md": "# T\n", "-y.md": OUTSIDE_FORMATTED}, "")


@pytest.mark.parametrize(
    "name",
    [
        pytest.param("k=v.md", id="an awk assignment"),
        pytest.param("-x.md", id="an option"),
    ],
)
def test_the_markdown_formatter_takes_every_name_as_a_file(tmp_path, name):
    builder = md_repo().with_file(name, WITH_BLOCK)

    root, done = formatter(builder, tmp_path, "markdown", "fmt", name)

    assert (done.returncode, (root / name).read_text()) == (0, OUTSIDE_FORMATTED)


def test_a_tracked_symlink_is_not_followed_out_of_the_repo(tmp_path):
    outside = tmp_path / "outside.md"
    outside.write_text("#  Out\n")
    builder = md_repo().with_tracked_symlink("x.md", str(outside))

    _root, done = run(builder, tmp_path, "--all")

    assert (done.returncode, outside.read_text()) == (0, "#  Out\n")


def test_a_tracked_symlink_is_given_to_no_formatter(tmp_path):
    outside = tmp_path / "outside.md"
    outside.write_text("#  Out\n")
    builder = (
        fakes()
        .with_fake_formatter("markdown", MD)
        .with_tracked_symlink("x.md", str(outside))
    )

    got = dispatch(builder, tmp_path, "--all")

    assert got == Dispatch(0, ())
