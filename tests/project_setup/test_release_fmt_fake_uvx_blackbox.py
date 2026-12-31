"""The release's script/fmt and markdown formatter, given a fake uvx, black-box.

Real shell scripts from the formatter release in a real git repo; the only
stub is a `uvx` first on PATH that records its argv and exits 0, the
third-party boundary. What uvx was asked to run is read from that record.
The file is small because the rule is shell glue: the happy path is the
local row, the CI row adds --check, and the managed block is the one case
whose file goes through a temporary copy. mdformat's real behaviour is
proven by the slow contract tests in contract/test_release_fmt_real_uvx.py,
which check what this fake assumes: the pinned argv, with --check under CI,
exits 0 on already formatted input, and so does the argv without it locally.
"""

import subprocess
from dataclasses import dataclass

import pytest

from project_setup import a
from project_setup.scripts import formatter_release_dir

OPEN = "<!-- workflow:project-setup -->"
CLOSE = "<!-- /workflow:project-setup -->"
BLOCK_FILE = f"# T\n\n{OPEN}\n\n#  Setup\n\n{CLOSE}\n"


@dataclass(frozen=True)
class Run:
    exit_code: int
    calls: tuple


@dataclass(frozen=True)
class BlockRun:
    exit_code: int
    text: str
    calls: tuple
    copy_is_outside_repo: bool


def pinned(*tail):
    return " ".join((a.PINNED, *tail))


@pytest.mark.parametrize(
    ("ci", "mode"),
    [
        pytest.param(False, "", id="locally the files are formatted"),
        pytest.param(True, "--check ", id="with CI set they are only checked"),
    ],
)
def test_markdown_files_go_to_the_pinned_uvx_and_decisions_does_not(tmp_path, ci, mode):
    repo = (
        a.release_fmt_repo(tmp_path / "repo")
        .with_tracked("a.md", "# A\n")
        .with_tracked("docs/decisions.md", "# D\n")
        .with_tracked("b.md", "# B\n")
        .with_fake_uvx()
    )
    (tmp_path / "repo").mkdir()
    repo.build()

    done = repo.run("--all", ci=ci)

    assert Run(done.returncode, repo.calls()) == Run(
        0, (pinned(f"{mode}./a.md ./b.md"),)
    )


def test_a_file_with_a_managed_block_is_formatted_as_a_copy_and_comes_back_as_it_was(
    tmp_path,
):
    root = tmp_path / "repo"
    root.mkdir()
    repo = (
        a.release_fmt_repo(root)
        .with_tracked("a.md", BLOCK_FILE)
        .with_fake_uvx()
        .build()
    )

    done = repo.run("--all")

    (call,) = repo.calls()
    head, _, copy = call.rpartition(" ")
    assert BlockRun(
        done.returncode,
        repo.text("a.md"),
        (head,),
        copy.endswith("/a.md") and not copy.startswith(str(root)),
    ) == BlockRun(0, BLOCK_FILE, (pinned().rstrip(),), True)


def test_the_releases_markdown_formatter_claims_md_markdown_and_MD_files():
    markdown = formatter_release_dir() / "files" / "script" / "fmt.d" / "markdown"

    done = subprocess.run(
        ["sh", str(markdown), "file-types"],
        capture_output=True,
        text=True,
        check=False,
    )

    assert (done.returncode, done.stdout) == (0, "md markdown MD\n")
