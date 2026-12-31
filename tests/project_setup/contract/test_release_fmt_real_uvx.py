"""The release's script/fmt with the real uvx and the pinned mdformat, black-box.

Contract tests: the fake uvx of test_release_fmt_fake_uvx_blackbox.py stands
for this one, so these run the same scripts against the real uvx (network on
first use) and show whether the pinned argv does what the fake assumes. The
fake's two assumptions are these cases: an already formatted file exits 0 and
stays as it was, both under --check (CI set) and without it. That case is one
table over the fake and the real uvx with the same expected state, so drift
shows; only its real rows are slow, and every other test here uses the real
uvx and is slow. The others: wrapping, a CI check that fails a file mdformat
would change, docs/decisions.md left alone, a managed block kept byte for
byte.
"""

from dataclasses import dataclass

import pytest

from project_setup import a

OPEN = "<!-- workflow:project-setup -->"
CLOSE = "<!-- /workflow:project-setup -->"
WORDS = (
    "alpha bravo charlie delta echo foxtrot golf hotel india juliet kilo lima mike tan"
)
LINE = f"{WORDS}\n"
UNFORMATTED = "#  T\n"
FORMATTED = "# T\n"
BLOCK_FILE = f"# T\n\n{OPEN}\n\n#  Setup\n\n*   an item\n\n{WORDS}\n\n{CLOSE}\n"


@dataclass(frozen=True)
class Wrapped:
    exit_code: int
    lines_over_72: tuple
    words: tuple


@dataclass(frozen=True)
class Formatted:
    exit_code: int
    a: str
    b: str


@dataclass(frozen=True)
class Run:
    exit_code: int
    text: str


def repo_with(tmp_path, path, text):
    root = tmp_path / "repo"
    root.mkdir()
    return a.release_fmt_repo(root).with_tracked(path, text).build()


@pytest.mark.slow
def test_a_long_prose_line_is_wrapped_at_72_and_keeps_its_words(tmp_path):
    repo = repo_with(tmp_path, "a.md", LINE)

    done = repo.run("--all")

    text = repo.text("a.md")
    assert len(LINE.rstrip()) == 81
    assert Wrapped(
        done.returncode,
        tuple(line for line in text.splitlines() if len(line) > 72),
        tuple(text.split()),
    ) == Wrapped(0, (), tuple(WORDS.split()))


@pytest.mark.slow
def test_ci_fails_a_file_mdformat_would_change_and_leaves_it_alone(tmp_path):
    repo = repo_with(tmp_path, "a.md", UNFORMATTED)

    done = repo.run(ci=True)

    assert Run(done.returncode, repo.text("a.md")) == Run(1, UNFORMATTED)


@pytest.mark.slow
def test_ci_passes_decisions_md_whatever_its_lines_hold(tmp_path):
    repo = repo_with(tmp_path, "docs/decisions.md", LINE)

    done = repo.run("--all", ci=True)

    assert Run(done.returncode, repo.text("docs/decisions.md")) == Run(0, LINE)


@pytest.mark.slow
def test_a_managed_block_survives_a_full_format_byte_for_byte(tmp_path):
    repo = repo_with(tmp_path, "a.md", BLOCK_FILE)

    done = repo.run("--all")

    assert Run(done.returncode, repo.text("a.md")) == Run(0, BLOCK_FILE)


@pytest.mark.parametrize(
    "real",
    [
        pytest.param(False, id="fake uvx"),
        pytest.param(True, id="real uvx", marks=pytest.mark.slow),
    ],
)
@pytest.mark.parametrize(
    "ci",
    [
        pytest.param(False, id="locally"),
        pytest.param(True, id="with CI set, where the argv carries --check"),
    ],
)
def test_already_formatted_files_exit_0_and_stay_as_they_were(tmp_path, ci, real):
    root = tmp_path / "repo"
    root.mkdir()
    builder = (
        a.release_fmt_repo(root)
        .with_tracked("a.md", FORMATTED)
        .with_tracked("b.md", FORMATTED)
    )
    repo = (builder if real else builder.with_fake_uvx()).build()

    done = repo.run("--all", ci=ci)

    assert Formatted(
        done.returncode, repo.text("a.md"), repo.text("b.md")
    ) == Formatted(0, FORMATTED, FORMATTED)
