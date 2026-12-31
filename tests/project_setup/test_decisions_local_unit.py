"""Solitary unit tests of what a repo's script/local/decisions.py changes in script/decisions.

output_path reads the DECISIONS_OUT knob from a module-like object,
exit_code_of turns what decisions_after returned into the exit code, and
output_refusal refuses a path that has a link anywhere above it. They are
the rules; the wiring (module loaded, hook called last, nothing run on a
refusal) is proved in test_decisions_local_inprocess.py and once through
the real entry point in test_decisions_local_blackbox.py.
output_refusal reads the filesystem, so its cases build a shape under a
tmp_path, as test_decisions_output_unit.py does.
"""

from pathlib import Path
from types import SimpleNamespace

import pytest

from project_setup.scripts import load_script

decisions = load_script("decisions")

DEFAULT_OUT = "docs/decisions.md"


def test_a_local_module_that_sets_no_knob_writes_the_index_to_docs_decisions_md():
    assert decisions.output_path(SimpleNamespace()) == DEFAULT_OUT


@pytest.mark.parametrize(
    "local, want",
    [
        pytest.param(None, DEFAULT_OUT, id="no local module"),
        pytest.param(
            SimpleNamespace(DECISIONS_OUT=""), DEFAULT_OUT, id="an empty path"
        ),
        pytest.param(SimpleNamespace(DECISIONS_OUT=0), DEFAULT_OUT, id="a zero"),
        pytest.param(SimpleNamespace(DECISIONS_OUT=None), DEFAULT_OUT, id="None"),
        pytest.param(
            SimpleNamespace(DECISIONS_OUT=Path("docs/adr/decisions.md")),
            "docs/adr/decisions.md",
            id="a pathlib path works like its string",
        ),
        pytest.param(
            SimpleNamespace(DECISIONS_OUT="docs/adr/decisions.md"),
            "docs/adr/decisions.md",
            id="a path set",
        ),
    ],
)
def test_output_path(local, want):
    assert decisions.output_path(local) == want


@pytest.mark.parametrize(
    "returned, want",
    [
        pytest.param(None, 0, id="a hook that returns nothing"),
        pytest.param(0, 0, id="a hook that returns 0"),
        pytest.param(4, 4, id="a hook that returns 4"),
    ],
)
def test_exit_code_of(returned, want):
    assert decisions.exit_code_of(returned) == want


def nothing_yet(root):
    pass


def real_directories(root):
    (root / "docs" / "adr").mkdir(parents=True)


def docs_linked_above_a_real_adr(root):
    (root / "outside" / "adr").mkdir(parents=True)
    (root / "docs").symlink_to(root / "outside")


def top_directory_linked_three_levels_up(root):
    (root / "outside" / "b" / "c").mkdir(parents=True)
    (root / "a").symlink_to(root / "outside")


@pytest.mark.parametrize(
    "layout, out, want_refused",
    [
        pytest.param(
            nothing_yet, "docs/adr/decisions.md", False, id="no directory exists yet"
        ),
        pytest.param(
            real_directories,
            "docs/adr/decisions.md",
            False,
            id="real directories all the way",
        ),
        pytest.param(
            docs_linked_above_a_real_adr,
            "docs/adr/decisions.md",
            True,
            id="the grandparent is a link",
        ),
        pytest.param(
            top_directory_linked_three_levels_up,
            "a/b/c/decisions.md",
            True,
            id="the top directory three levels up is a link",
        ),
    ],
)
def test_output_refusal_looks_at_every_directory_above_the_path(
    layout, out, want_refused, monkeypatch, tmp_path
):
    monkeypatch.chdir(tmp_path)
    layout(tmp_path)

    refusal = decisions.output_refusal(out)

    assert (refusal is not None) == want_refused


@pytest.mark.parametrize(
    "out",
    [
        pytest.param("/srv/index/decisions.md", id="an absolute path"),
        pytest.param(
            "../index/decisions.md", id="a path that starts by leaving the repo"
        ),
        pytest.param(
            "docs/../../index/decisions.md",
            id="a path that leaves the repo after a directory",
        ),
    ],
)
def test_output_refusal_refuses_a_path_outside_the_repo_and_names_it(
    out, monkeypatch, tmp_path
):
    monkeypatch.chdir(tmp_path)

    assert out in str(decisions.output_refusal(out))


def test_output_refusal_does_not_mistake_a_name_starting_with_dots_for_a_parent_directory(
    monkeypatch, tmp_path
):
    monkeypatch.chdir(tmp_path)

    assert decisions.output_refusal("..docs/decisions.md") is None


@pytest.mark.parametrize(
    "layout, out, want",
    [
        pytest.param(
            docs_linked_above_a_real_adr,
            "docs/adr/decisions.md",
            "script/decisions: docs is a symlink; refusing to write through it",
            id="only the grandparent is a link",
        ),
        pytest.param(
            top_directory_linked_three_levels_up,
            "a/b/c/decisions.md",
            "script/decisions: a is a symlink; refusing to write through it",
            id="only the top directory three levels up is a link",
        ),
    ],
)
def test_output_refusal_names_the_directory_that_is_the_link(
    layout, out, want, monkeypatch, tmp_path
):
    monkeypatch.chdir(tmp_path)
    layout(tmp_path)

    assert decisions.output_refusal(out) == want
