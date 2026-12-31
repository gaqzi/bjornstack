"""What the real bd does with a prefix and with config keys, which the shim in shims.py mirrors.

The install tests run against a shim bd (shims.FAKE_BD). These cases fail
when the real bd stops behaving as the shim assumes: `bd init --prefix`
keeps the prefix out of config.yaml (it lives in metadata.json),
`bd config set dolt.K` writes K nested under dolt:, and the prefix cannot
be set through `bd config set`. Never run with --shared-server: the shared
dolt server is the user's.
"""

import json
import subprocess
from dataclasses import dataclass

import pytest

from project_setup.scripts import real_bd_env


@dataclass(frozen=True)
class Initialised:
    uncommented_issue_prefix: bool
    dolt_database: str


def real_bd(directory, *args):
    return subprocess.run(
        ["bd", *args],
        cwd=directory,
        env=real_bd_env(directory),
        capture_output=True,
        text=True,
        check=False,
    )


def init_with_prefix(entry):
    directory = entry / "fresh"
    directory.mkdir()
    done = real_bd(directory, "init", "--prefix", "sh", "--non-interactive")
    assert done.returncode == 0, done.stderr


@pytest.fixture
def fresh_dir(copy_of_built, tmp_path):
    """The case's own copy of a repo after `bd init --prefix sh`."""
    entry = copy_of_built("bd-init-prefix", init_with_prefix, tmp_path / "entry")
    return entry / "fresh"


def test_bd_init_with_a_prefix_keeps_it_out_of_config_yaml_and_names_the_database_after_it(
    real_bd_template, fresh_dir
):
    directory = fresh_dir
    config = (directory / ".beads" / "config.yaml").read_text()
    metadata = json.loads((directory / ".beads" / "metadata.json").read_text())

    got = Initialised(
        uncommented_issue_prefix=any(
            line.startswith("issue-prefix:") for line in config.splitlines()
        ),
        dolt_database=metadata["dolt_database"],
    )

    assert got == Initialised(uncommented_issue_prefix=False, dolt_database="sh")


def test_bd_config_set_of_a_dolt_key_writes_it_nested_under_dolt(
    real_bd_template, fresh_dir
):
    real_bd(fresh_dir, "config", "set", "dolt.auto-commit", "on")

    config = (fresh_dir / ".beads" / "config.yaml").read_text()
    assert 'dolt:\n    auto-commit: "on"\n' in config


def test_bd_config_set_of_the_issue_prefix_is_refused(real_bd_template, fresh_dir):
    done = real_bd(fresh_dir, "config", "set", "issue-prefix", "sh")

    assert done.returncode != 0
