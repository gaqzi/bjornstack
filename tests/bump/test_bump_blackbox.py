"""script/bump, black-box: the real script, run by subprocess in a tmp tree.

script/bump finds the repo root from its own path, so each case copies the
real script next to the two manifests it rewrites and runs it as
python3 <copy> from an unrelated directory that has no flake.nix at or above
it, because the shebang's nix develop would fail there. The
outline cases start from copies of the repo's real manifests, with their
current version rewritten to 0.1.0 so the cases survive later bumps, and
expect that text with only the version string replaced; the rollover,
metadata and unmatchable cases use small made-up manifests, because the real
ones have none of those shapes. The file is small because there is no lower
layer: the script is a thin coordinator over a version string and two
files. Every case is one run compared as one value: an Outcome, or for the git
case a GitState.
"""

import json
import shutil
import subprocess
import sys
from dataclasses import dataclass, replace
from pathlib import Path

import pytest

REPO = Path(__file__).resolve().parents[2]
REAL_SCRIPT = REPO / "script" / "bump"
PLUGIN = "plugin/.claude-plugin/plugin.json"
MARKETPLACE = ".claude-plugin/marketplace.json"
_LIVE_VERSION = json.loads((REPO / PLUGIN).read_text())["version"]
REAL_PLUGIN = (REPO / PLUGIN).read_text().replace(
    f'"version": "{_LIVE_VERSION}"', '"version": "0.1.0"'
)
REAL_MARKETPLACE = (REPO / MARKETPLACE).read_text().replace(
    f'"version": "{_LIVE_VERSION}"', '"version": "0.1.0"'
)
USAGE = "usage: script/bump major|minor|patch\n"
REAL_START = {"plugin": REAL_PLUGIN, "marketplace": REAL_MARKETPLACE}


@dataclass(frozen=True)
class Outcome:
    exit_code: int
    plugin: str
    marketplace: str
    stdout: str
    stderr: str


@dataclass(frozen=True)
class GitState:
    status: str
    head: str
    tags: str


def plugin_manifest(version):
    return (
        "{\n"
        '  "name": "bjornstack",\n'
        '  "description": "Engineering judgment as code.",\n'
        f'  "version": "{version}",\n'
        '  "author": {\n'
        '    "name": "gaqzi"\n'
        "  }\n"
        "}\n"
    )


def marketplace_entry(name, version):
    version_line = "" if version is None else f'      "version": "{version}",\n'
    return (
        "    {\n"
        f'      "name": "{name}",\n'
        '      "source": "./plugin",\n'
        f"{version_line}"
        '      "category": "productivity"\n'
        "    }"
    )


def marketplace_manifest(
    *, version="0.1.0", metadata_version=None, entry_versions=None
):
    entries = [version] if entry_versions is None else entry_versions
    metadata = (
        ""
        if metadata_version is None
        else f'  "metadata": {{\n    "version": "{metadata_version}"\n  }},\n'
    )
    plugins = ",\n".join(
        marketplace_entry(f"bjornstack{i}", v) for i, v in enumerate(entries)
    )
    return (
        "{\n"
        '  "name": "bjornstack",\n'
        '  "owner": {\n'
        '    "name": "gaqzi"\n'
        "  },\n"
        f"{metadata}"
        '  "plugins": [\n'
        f"{plugins}\n"
        "  ]\n"
        "}\n"
    )


def real_outcome(version, **overrides):
    """The repo's real manifests with only the version string replaced."""
    line = '"version": "0.1.0"'
    return outcome(
        version=version,
        plugin=REAL_PLUGIN.replace(line, f'"version": "{version}"'),
        marketplace=REAL_MARKETPLACE.replace(line, f'"version": "{version}"'),
        **overrides,
    )


def outcome(version="0.1.1", start="0.1.0", **overrides):
    clean = Outcome(
        exit_code=0,
        plugin=plugin_manifest(version),
        marketplace=marketplace_manifest(version=version),
        stdout=f"{start} -> {version}\n",
        stderr="",
    )
    return replace(clean, **overrides)


def refused(exit_code, stderr, **overrides):
    """A run that changed nothing: both manifests at the start version."""
    return outcome(
        version="0.1.0", exit_code=exit_code, stdout="", stderr=stderr, **overrides
    )


def repo_path(tmp_path, relative):
    return str(tmp_path / "repo" / relative)


def lay_out(tmp_path, *, start="0.1.0", plugin=None, marketplace=None):
    root = tmp_path / "repo"
    (root / "script").mkdir(parents=True)
    shutil.copy2(REAL_SCRIPT, root / "script" / "bump")
    for path, text in (
        (PLUGIN, plugin or plugin_manifest(start)),
        (MARKETPLACE, marketplace or marketplace_manifest(version=start)),
    ):
        (root / path).parent.mkdir(parents=True, exist_ok=True)
        (root / path).write_text(text)
    return root


def run_bump(tmp_path, root, args):
    elsewhere = tmp_path / "elsewhere"
    elsewhere.mkdir()
    return subprocess.run(
        [sys.executable, str(root / "script" / "bump"), *args],
        cwd=elsewhere,
        capture_output=True,
        text=True,
        check=False,
    )


def bump(tmp_path, args, **tree):
    root = lay_out(tmp_path, **tree)
    done = run_bump(tmp_path, root, args)
    return Outcome(
        exit_code=done.returncode,
        plugin=(root / PLUGIN).read_text(),
        marketplace=(root / MARKETPLACE).read_text(),
        stdout=done.stdout,
        stderr=done.stderr,
    )


def git(root, *args):
    return subprocess.run(
        ["git", "-c", "user.name=t", "-c", "user.email=t@example.com",
         "-c", "commit.gpgsign=false", *args],
        cwd=root,
        capture_output=True,
        text=True,
        check=True,
    ).stdout


def git_state(root):
    return GitState(
        status=git(root, "status", "--porcelain"),
        head=git(root, "rev-parse", "HEAD"),
        tags=git(root, "tag"),
    )


@pytest.mark.parametrize(
    ("part", "want"),
    [
        pytest.param("patch", "0.1.1", id="patch raises patch"),
        pytest.param("minor", "0.2.0", id="minor raises minor"),
        pytest.param("major", "1.0.0", id="major raises major"),
    ],
)
def test_each_part_bumps_the_real_manifests_and_changes_only_the_version_lines(
    tmp_path, part, want
):
    assert bump(tmp_path, [part], **REAL_START) == real_outcome(want)


@pytest.mark.parametrize(
    ("start", "part", "want"),
    [
        pytest.param(
            "1.6.0", "major", "2.0.0", id="major resets minor and patch"
        ),
        pytest.param(
            "1.6.0", "minor", "1.7.0", id="minor raises minor and keeps patch at zero"
        ),
        pytest.param(
            "1.9.9", "major", "2.0.0", id="major from nines resets minor and patch"
        ),
        pytest.param(
            "1.9.9",
            "minor",
            "1.10.0",
            id="minor past nine goes to ten and resets patch",
        ),
        pytest.param(
            "1.9.9",
            "patch",
            "1.9.10",
            id="patch past nine goes to ten without carrying",
        ),
    ],
)
def test_each_part_bumps_both_manifests_to_the_literal_version(
    tmp_path, start, part, want
):
    assert bump(tmp_path, [part], start=start) == outcome(version=want, start=start)


def test_a_bump_in_a_git_repo_only_modifies_the_manifests_and_never_commits_or_tags(
    tmp_path,
):
    root = lay_out(tmp_path, plugin=REAL_PLUGIN, marketplace=REAL_MARKETPLACE)
    git(root, "init")
    git(root, "add", ".")
    git(root, "commit", "-m", "start")
    head = git(root, "rev-parse", "HEAD")

    run_bump(tmp_path, root, ["patch"])

    assert git_state(root) == GitState(
        status=f" M {MARKETPLACE}\n M {PLUGIN}\n", head=head, tags=""
    )


@pytest.mark.parametrize(
    "args",
    [
        pytest.param([], id="no argument"),
        pytest.param(["release"], id="an unknown argument"),
        pytest.param(["major", "minor"], id="two arguments"),
        pytest.param(["Patch"], id="the right word in the wrong case"),
    ],
)
def test_rejected_arguments_exit_with_usage_and_leave_both_manifests_untouched(
    tmp_path, args
):
    assert bump(tmp_path, args) == refused(2, USAGE)


def test_patch_moves_every_plugins_entry_and_leaves_metadata_version_alone(tmp_path):
    before = marketplace_manifest(
        metadata_version="0.1.0", entry_versions=["0.1.0", "0.1.0"]
    )

    assert bump(tmp_path, ["patch"], marketplace=before) == outcome(
        marketplace=marketplace_manifest(
            metadata_version="0.1.0", entry_versions=["0.1.1", "0.1.1"]
        )
    )


@pytest.mark.parametrize(
    ("plugin", "marketplace", "message"),
    [
        pytest.param(
            plugin_manifest("0.1.0"),
            '{\n  "name": "bjornstack"\n}\n',
            "script/bump: no plugins array in {marketplace}\n",
            id="a marketplace without a plugins array",
        ),
        pytest.param(
            plugin_manifest("0.1.0"),
            marketplace_manifest(entry_versions=[None]),
            "script/bump: expected to rewrite 1 version field(s) in {marketplace},"
            " found 0\n",
            id="a plugins entry without a version",
        ),
        pytest.param(
            plugin_manifest("0.1"),
            marketplace_manifest(),
            "script/bump: version '0.1' in {plugin} is not major.minor.patch\n",
            id="a plugin version that is not major.minor.patch",
        ),
    ],
)
def test_a_manifest_it_cannot_match_exits_one_and_writes_neither_file(
    tmp_path, plugin, marketplace, message
):
    want = refused(
        1,
        message.format(
            marketplace=repo_path(tmp_path, MARKETPLACE),
            plugin=repo_path(tmp_path, PLUGIN),
        ),
        plugin=plugin,
        marketplace=marketplace,
    )

    assert bump(tmp_path, ["patch"], plugin=plugin, marketplace=marketplace) == want
