"""Resources only: the fake bd, a repo to run a script in, a real bd database.

Requesting real_bd_template or real_bd_dir is the only way into the real-bd
run: the case is marked `slow` automatically when it uses either, never
by hand.
"""

import json
import shutil
import subprocess
import sys
from pathlib import Path

import pytest

from project_setup import a, fake_bd
from project_setup.built_once import built_once
from project_setup.scripts import real_bd_env


@pytest.fixture(scope="session")
def fake_bin(tmp_path_factory):
    bin_dir = tmp_path_factory.mktemp("fake-bin")
    bd = bin_dir / "bd"
    with open(fake_bd.__file__) as source:
        bd.write_text(f"#!{sys.executable}\n" + source.read())
    bd.chmod(0o755)
    # the copied script's #! line starts it as `nix develop --no-warn-dirty -c python3 <script>`:
    # this nix runs what follows -c, and python3 is the session's interpreter
    nix = bin_dir / "nix"
    nix.write_text(
        '#!/bin/sh\nwhile [ "$1" != -c ]; do shift; done\nshift\nexec "$@"\n'
    )
    nix.chmod(0o755)
    (bin_dir / "python3").symlink_to(sys.executable)
    return bin_dir


@pytest.fixture
def repo(tmp_path):
    root = tmp_path / "repo"
    (root / "script").mkdir(parents=True)
    (root / ".beads").mkdir()
    (root / ".bjornstack").mkdir()
    (root / ".bjornstack" / "project-areas.json").write_text(
        a.areas_file("api", "web")
    )
    return root


HERE = Path(__file__).parent


def pytest_collection_modifyitems(items):
    # every case that uses a real bd database is marked `slow`, so the suite can split on it
    for item in items:
        if "real_bd_template" in item.fixturenames:
            item.add_marker(pytest.mark.slow)
    # every case under this folder is marked `project_setup`, so
    # `pytest -m project_setup` selects them; the hook sees the whole
    # session's items, so the path decides
    for item in items:
        if HERE in item.path.parents:
            item.add_marker(pytest.mark.project_setup)


@pytest.fixture(scope="session")
def shared_tmp(request, tmp_path_factory):
    """A directory of this run's own, the same one for every xdist worker."""
    base = tmp_path_factory.getbasetemp()
    return base.parent if hasattr(request.config, "workerinput") else base


@pytest.fixture
def copy_of_built(shared_tmp):
    """Copy to `to` what `build` makes, which is made once a run (built_once)."""

    def copy(name, build, to):
        shutil.copytree(built_once(shared_tmp, name, build), to, symlinks=True)
        return to

    return copy


def init_template(directory):
    subprocess.run(
        ["bd", "init", "--non-interactive"],
        cwd=directory,
        env=real_bd_env(directory),
        check=True,
        capture_output=True,
        text=True,
    )
    metadata = json.loads((directory / ".beads" / "metadata.json").read_text())
    assert metadata["dolt_mode"] == "embedded"
    assert (directory / ".beads" / "embeddeddolt" / metadata["dolt_database"]).is_dir()


@pytest.fixture(scope="session")
def real_bd_template(shared_tmp):
    """One embedded `bd init` per run, copied for every case.

    Requesting this fixture, directly or through real_bd_dir, is the only way
    into the real-bd run: it marks the case `slow` automatically.
    """
    if shutil.which("bd") is None:
        pytest.fail("a real bd is required on PATH for the contract suite")
    return built_once(shared_tmp, "real-bd-template", init_template)


@pytest.fixture
def real_bd_dir(real_bd_template, tmp_path):
    """A copy of the initialised database for the case alone: cases share nothing and may run in parallel.

    Requesting this fixture is the only way into the real-bd run: it marks the
    case `slow` automatically.
    """
    directory = tmp_path / "real-bd"
    shutil.copytree(real_bd_template, directory)
    return directory


@pytest.fixture
def real_bd_empty_export(real_bd_dir):
    done = subprocess.run(
        ["bd", "export"],
        cwd=real_bd_dir,
        env=real_bd_env(real_bd_dir),
        check=True,
        capture_output=True,
        text=True,
    )
    return done.stdout
