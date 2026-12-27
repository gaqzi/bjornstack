"""bs-fmt's argument rules, run in process through bs_checks.cli.main.

The black-box file proves a project gets the command from the flake;
test_bs_fmt_repo.py runs it on real git repositories.
"""

from dataclasses import dataclass

import pytest

from bs_checks.cli import main


@dataclass(frozen=True)
class Outcome:
    status: int
    stdout: str
    stderr: str


VERSION_PRINTED = Outcome(status=0, stdout="bs-fmt abc123\n", stderr="")
REFUSED = Outcome(status=2, stdout="", stderr="usage: script/fmt [--all]\n")


@pytest.mark.parametrize(
    "argv,want",
    [
        (["--version"], VERSION_PRINTED),
        (["--help"], REFUSED),
        (["--version", "extra"], REFUSED),
        (["--all", "extra"], REFUSED),
    ],
    ids=[
        "--version alone prints the version and exits 0",
        "another argument is refused with the usage line",
        "--version with something after it is refused with the usage line",
        "--all with something after it is refused with the usage line",
    ],
)
def test_main_answers_its_arguments(argv, want, capsys, tmp_path, monkeypatch):
    # Outside any project, so a wrong run cannot rewrite this repository.
    monkeypatch.chdir(tmp_path)

    status = main(argv, version="abc123")

    printed = capsys.readouterr()
    assert Outcome(status, printed.out, printed.err) == want
