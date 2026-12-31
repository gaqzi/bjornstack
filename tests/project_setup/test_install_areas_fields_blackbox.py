"""What the maintainer added to the areas document is written as given.

Black-box: an install whose --areas holds fields of the project's own, on an
area and beside "areas", and a single file in an area's dirs.
"""

import json

import pytest

from project_setup import a
from project_setup.installer import run_install

pytestmark = pytest.mark.slow

DOCUMENT = {
    "about": "the shop",
    "areas": {
        "billing": {
            "loads": [],
            "rules": [],
            "dirs": ["src/billing/", "src/invoice.py"],
            "side": True,
            "about": "text",
        }
    },
}


def test_an_install_keeps_the_projects_own_fields_and_a_file_in_dirs(tmp_path):
    root = a.repo().build(tmp_path / "repo")

    ran = run_install(root, "--areas", json.dumps(DOCUMENT))

    assert ran.exit_code == 0, ran.output
    written = json.loads((root / ".bjornstack" / "project-areas.json").read_text())
    assert written == DOCUMENT
