"""The dev shell provides a bd of its own, behind any bd the machine had.

script/test runs inside `nix develop`, so PATH here is the dev shell's: a
shell without a beads package fails, nothing is skipped. That the machine's
bd is not shadowed shows only on a machine that has one. One case, with no
lower layer.
"""

import os
import re
from pathlib import Path

BEADS_BIN = re.compile(r"/nix/store/[a-z0-9]{32}-beads(-[^/]+)?/bin")


def holds_bd(entry):
    return os.access(Path(entry) / "bd", os.X_OK)


def fallback_and_shadowed(entries):
    """The last beads package entry, and the machine's bd entries behind it."""
    fallback = max(
        (i for i, e in enumerate(entries) if BEADS_BIN.fullmatch(e) and holds_bd(e)),
        default=-1,
    )
    shadowed = [
        e
        for e in entries[fallback + 1 :]
        if not e.startswith("/nix/store/") and holds_bd(e)
    ]
    return fallback >= 0, shadowed


def test_path_holds_a_beads_package_bd_after_every_bd_of_the_machines_own():
    entries = os.environ["PATH"].split(os.pathsep)

    assert fallback_and_shadowed(entries) == (True, []), (
        "expected PATH to hold a /nix/store beads package's bin with bd, and no "
        "bd from outside the store behind it, as (provided, those behind); "
        "run the tests inside `nix develop`"
    )
