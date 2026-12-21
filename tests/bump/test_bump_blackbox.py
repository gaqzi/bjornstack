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
USAGE = "usage: script/bump [--target plugin|go] major|minor|patch\n"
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
        pytest.param(["--target", "elm", "patch"], id="an unknown target"),
        pytest.param(["--target"], id="a target flag with no value"),
        pytest.param(["--target", "go"], id="the go target with no level"),
    ],
)
def test_rejected_arguments_exit_with_usage_and_leave_both_manifests_untouched(
    tmp_path, args
):
    assert bump(tmp_path, args) == refused(2, USAGE)


def test_the_plugin_target_is_the_default(tmp_path):
    assert bump(tmp_path, ["patch"]) == outcome()


def test_naming_the_plugin_target_bumps_the_plugin(tmp_path):
    assert bump(tmp_path, ["--target", "plugin", "patch"]) == outcome()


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


MAIN_GO = "guards/go/cmd/bs-guards-go/main.go"
V010 = "guards/go/v0.1.0"
CHANGED = {MAIN_GO: "package main // changed\n"}


@dataclass(frozen=True)
class GoOutcome:
    exit_code: int
    stdout: str
    stderr: str
    tags: str
    at_head: str
    status: str


def go_repo(tmp_path, history):
    """A git repo at the tree root; history is (files, tags) steps after a base commit.

    A step with files commits them; each tag in the step then marks the
    current commit.
    """
    root = lay_out(tmp_path, plugin=REAL_PLUGIN, marketplace=REAL_MARKETPLACE)
    write_files(root, {MAIN_GO: "package main\n"})
    git(root, "init", "-q", "-b", "main")
    git(root, "add", ".")
    git(root, "commit", "-q", "-m", "base")
    for files, tags in history:
        if files:
            write_files(root, files)
            git(root, "add", "-A")
            git(root, "commit", "-q", "-m", "step")
        for tag in tags:
            git(root, "tag", tag)
    return root


def write_files(root, files):
    for path, text in files.items():
        (root / path).parent.mkdir(parents=True, exist_ok=True)
        (root / path).write_text(text)


def go_bump(tmp_path, history, level="minor", dirty=None, move_head=()):
    root = go_repo(tmp_path, history)
    if move_head:
        git(root, *move_head)
    write_files(root, dirty or {})
    done = run_bump(tmp_path, root, ["--target", "go", level])
    return GoOutcome(
        exit_code=done.returncode,
        stdout=done.stdout,
        stderr=done.stderr,
        tags=git(root, "tag"),
        at_head=git(root, "tag", "--points-at", "HEAD"),
        status=git(root, "status", "--porcelain"),
    )


def released(tag, tags):
    return GoOutcome(
        exit_code=0, stdout=f"{tag}\n", stderr="", tags=tags, at_head=f"{tag}\n", status=""
    )


def refused_go(tags, at_head="", status="", stderr="", exit_code=1):
    return GoOutcome(
        exit_code=exit_code, stdout="", stderr=stderr, tags=tags, at_head=at_head,
        status=status,
    )


@pytest.mark.parametrize("level", ["patch", "minor", "major"])
def test_the_first_go_release_is_v0_1_0_whatever_the_level(tmp_path, level):
    assert go_bump(tmp_path, [], level) == released(V010, f"{V010}\n")


@pytest.mark.parametrize(
    ("existing", "level", "want", "want_tags"),
    [
        pytest.param([V010], "patch", "guards/go/v0.1.1",
                     "guards/go/v0.1.0\nguards/go/v0.1.1\n", id="patch"),
        pytest.param([V010], "minor", "guards/go/v0.2.0",
                     "guards/go/v0.1.0\nguards/go/v0.2.0\n", id="minor"),
        pytest.param([V010], "major", "guards/go/v1.0.0",
                     "guards/go/v0.1.0\nguards/go/v1.0.0\n", id="major"),
        pytest.param(["guards/go/v0.9.9"], "minor", "guards/go/v0.10.0",
                     "guards/go/v0.10.0\nguards/go/v0.9.9\n",
                     id="minor past nine goes to ten"),
        pytest.param(["guards/go/v0.9.0", "guards/go/v0.10.0"], "patch",
                     "guards/go/v0.10.1",
                     "guards/go/v0.10.0\nguards/go/v0.10.1\nguards/go/v0.9.0\n",
                     id="the highest by semver wins, not by text"),
    ],
)
def test_a_later_go_release_raises_the_highest_guards_tag_by_the_level(
    tmp_path, existing, level, want, want_tags
):
    history = [({}, tuple(existing)), (CHANGED, ())]

    assert go_bump(tmp_path, history, level) == released(want, want_tags)


def test_other_tags_do_not_affect_the_go_version(tmp_path):
    history = [
        ({}, (V010, "v9.9.9")),
        (CHANGED, ("plugin/v5.0.0",)),
    ]

    assert go_bump(tmp_path, history) == GoOutcome(
        exit_code=0,
        stdout="guards/go/v0.2.0\n",
        stderr="",
        tags="guards/go/v0.1.0\nguards/go/v0.2.0\nplugin/v5.0.0\nv9.9.9\n",
        at_head="guards/go/v0.2.0\nplugin/v5.0.0\n",
        status="",
    )


NOTHING = f"script/bump: nothing under guards/go changed since {V010}\n"


@pytest.mark.parametrize(
    "history",
    [
        pytest.param([({}, (V010,))], id="no commit since the tag"),
        pytest.param(
            [({}, (V010,)),
             ({"guards/go/README.md": "docs\n"}, ()),
             ({"guards/go/cmd/bs-guards-go/README.md": "nested docs\n"}, ()),
             ({"plugin/skills/x.md": "plugin change\n"}, ())],
            id="only markdown under guards/go and plugin files changed",
        ),
    ],
)
def test_nothing_changed_under_guards_go_since_the_tag_exits_one_and_tags_nothing(
    tmp_path, history
):
    got = go_bump(tmp_path, history)

    assert replace(got, at_head="") == refused_go(f"{V010}\n", stderr=NOTHING)


UNRELEASABLE = [({}, (V010,)), (CHANGED, ())]


@pytest.mark.parametrize(
    ("dirty", "status"),
    [
        pytest.param({MAIN_GO: "package main // dirty\n"}, f" M {MAIN_GO}\n",
                     id="a modified tracked file"),
        pytest.param({"guards/go/new.go": "package main\n"}, "?? guards/go/new.go\n",
                     id="an untracked file"),
    ],
)
def test_uncommitted_changes_under_guards_go_exit_one_and_tag_nothing(
    tmp_path, dirty, status
):
    got = go_bump(tmp_path, UNRELEASABLE, dirty=dirty)

    assert got.stderr.startswith("script/bump: ")
    assert "guards/go" in got.stderr
    assert replace(got, stderr="") == refused_go(f"{V010}\n", status=status)


@pytest.mark.parametrize(
    ("dirty", "status"),
    [
        pytest.param({MAIN_GO: "package main // dirty\n"}, f" M {MAIN_GO}\n",
                     id="a modified tracked file"),
        pytest.param({"guards/go/new.go": "package main\n"}, "?? guards/go/new.go\n",
                     id="an untracked file"),
    ],
)
def test_uncommitted_changes_under_guards_go_block_the_first_release_too(
    tmp_path, dirty, status
):
    got = go_bump(tmp_path, [], dirty=dirty)

    assert got.stderr.startswith("script/bump: ")
    assert "guards/go" in got.stderr
    assert replace(got, stderr="") == refused_go("", status=status)


@pytest.mark.parametrize(
    ("dirty", "status"),
    [
        pytest.param({"plugin/notes.txt": "untracked\n"}, "?? plugin/notes.txt\n",
                     id="an untracked file outside guards/go"),
        pytest.param({PLUGIN: REAL_PLUGIN + "\n"}, f" M {PLUGIN}\n",
                     id="a modified manifest"),
    ],
)
def test_uncommitted_changes_outside_guards_go_do_not_block_a_release(
    tmp_path, dirty, status
):
    assert go_bump(tmp_path, UNRELEASABLE, dirty=dirty) == replace(
        released("guards/go/v0.2.0", f"{V010}\nguards/go/v0.2.0\n"), status=status
    )


def test_a_head_that_already_carries_a_guards_go_tag_exits_one_and_adds_none(
    tmp_path,
):
    history = [({}, ("guards/go/v0.2.0",)), (CHANGED, (V010,))]

    got = go_bump(tmp_path, history)

    assert got.stderr.startswith("script/bump: ")
    assert "guards/go" in got.stderr
    assert replace(got, stderr="") == refused_go(
        "guards/go/v0.1.0\nguards/go/v0.2.0\n", at_head=f"{V010}\n"
    )


@pytest.mark.parametrize(
    ("move_head", "names_head"),
    [
        pytest.param(
            ("checkout", "-q", "-b", "feature"), "HEAD is on feature", id="another-branch"
        ),
        pytest.param(("checkout", "-q", "--detach"), "HEAD is detached", id="detached-head"),
    ],
)
def test_a_head_off_main_exits_one_and_tags_nothing(tmp_path, move_head, names_head):
    got = go_bump(tmp_path, [], move_head=move_head)

    assert got.stderr.startswith("script/bump: ")
    assert names_head in got.stderr
    assert replace(got, stderr="") == refused_go("")


def test_a_tree_that_is_no_git_repository_fails_on_git_not_on_the_branch(tmp_path):
    root = lay_out(tmp_path, plugin=REAL_PLUGIN, marketplace=REAL_MARKETPLACE)

    done = run_bump(tmp_path, root, ["--target", "go", "minor"])

    assert done.returncode == 1
    assert done.stderr.startswith("script/bump: ")
    assert "git" in done.stderr
    assert "not on main" not in done.stderr
    assert "detached" not in done.stderr
    assert done.stdout == ""
