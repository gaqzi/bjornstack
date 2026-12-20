"""The dev shell puts GNU tools from the Nix store first on PATH.

script/test runs inside `nix develop`, so a tool that resolves anywhere but
/nix/store fails here; nothing is skipped. The file is small because it checks
one fact per tool and has no lower layer.
"""

import shutil
import subprocess

import pytest

TOOLS = [
    "stat", "date", "sed", "awk", "grep", "find", "xargs",
    "tar", "cmp", "bash", "sha256sum", "uuidgen", "getconf",
]


@pytest.mark.parametrize("tool", TOOLS)
def test_tool_resolves_into_the_nix_store(tool):
    path = shutil.which(tool)

    assert path is not None and path.startswith("/nix/store/"), (
        f"expected `command -v {tool}` to print a path under /nix/store/, "
        f"got {path!r}; run the tests inside `nix develop`"
    )


@pytest.mark.parametrize("tool", ["stat", "sed"])
def test_tool_is_gnu(tool):
    first_line = subprocess.run(
        [tool, "--version"], capture_output=True, text=True, check=True
    ).stdout.splitlines()[0]

    assert "GNU" in first_line, f"expected `{tool} --version` to say GNU, got {first_line!r}"
