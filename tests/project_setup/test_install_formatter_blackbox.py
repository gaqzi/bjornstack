"""Black-box tests of script/install shipping script/fmt and script/fmt.d/markdown.

Black-box only, with no unit layer beneath it: the installer is a sh script
with no functions to call, so its one entry point is the command line. The
installer never runs the formatter, so no uvx and no fake of one is needed;
a run of the installed script/fmt is tested with the release itself.

A fresh bd init repo (which a.repo() gives a `.tool-versions` of `uv 0.11.20`)
is installed with --release naming the newest shipped release that ships the
formatter, and read back as one Formatted state. The first test is the default: both scripts installed, executable and
byte-identical to the release's, the stamp listing both with the manifest
hashes, and the last output line. The refusals are one table over the start
state, since each is the same rule (check before the first write) on a
different input: no uv in .tool-versions, in its spellings that count and
those that do not; a script/fmt or script/fmt.d/markdown that differs, is a
symlink or cannot be written; script/fmt.d that is not a usable directory;
and precedence, where the older refusal for a differing script/context wins
over the uv one. A stamped repo whose target release ships script/fmt is
upgraded without the formatter: the stamp lists only the files the install wrote.
An upgrade rewrites the formatter files a stamp lists in
test_install_formatter_upgrade_blackbox.py.
Two more cases pin where the uv check sits on the beads path: after the
plans (a backup plan that asks is refused first) and before the first bd
call.

The release's own bytes and hashes are read from the shipped release, not
written here.
"""

import json
import os
from dataclasses import dataclass, replace

import pytest

from project_setup import a
from project_setup.installer import (
    API_AND_WEB_AREAS,
    install_formatter_release,
    run_install,
)
from project_setup.readback import refusal_keys, tree_drift, tree_snapshot
from project_setup.scripts import formatter_release_dir
from project_setup.shims import bd_calls_path, fake_bd_env, shared_home

RELEASE = formatter_release_dir()
MANIFEST = json.loads((RELEASE / "release.json").read_text())["files"]
FMT, MARKDOWN = "script/fmt", "script/fmt.d/markdown"
SHIPPED_FMT = (RELEASE / "files" / "script" / "fmt").read_bytes()
SHIPPED_MARKDOWN = (RELEASE / "files" / "script" / "fmt.d" / "markdown").read_bytes()
LAST_LINE = "script/fmt installed: call it from script/test so CI checks the markdown"
NO_UV = (
    "install: .tool-versions names no uv, which script/fmt.d/markdown runs mdformat "
    "through; add a uv line and run install again; nothing was written"
)
HEADING = f"refusing: these already exist and differ from release {RELEASE.name[:12]}:"
UNWRITABLE = "must be writable by this user; nothing was written"
SYMLINK = "is a symlink; refusing to write through it"
MINE = "echo mine\n"
BEFORE_FORMATTER = "33afaab5a955d168585684d256312ad7a86badcb5e6b23a604cb05349cf6f4ea"
WITH_FORMATTER = json.loads(
    (
        RELEASE.parent
        / "c75d0cb2eb3461d56974180bfd5bbeafd44e7c5ab5a173988d84a339fd08902e"
        / "release.json"
    ).read_text()
)
WITH_FLAKE_GUARD = json.loads(
    (
        RELEASE.parent
        / "3f2465c0caab064918e0e857318f3d9be888896109e973bdecd94bcb46eaf1fb"
        / "release.json"
    ).read_text()
)


@dataclass(frozen=True)
class Placed:
    identical_to_the_releases: bool
    executable: bool


@dataclass(frozen=True)
class Formatted:
    exit_code: int
    ends_with_the_install_notice: bool
    output_is_the_uv_message_alone: bool
    differ_heading_printed: bool
    named: tuple
    unwritable_said: bool
    symlink_said: bool
    repo_unchanged: bool
    fmt: object
    markdown: object
    stamp_hashes: tuple


def installed(**overrides):
    """A fresh install of the release: both scripts placed, the stamp holding their hashes."""
    return replace(
        Formatted(
            exit_code=0,
            ends_with_the_install_notice=True,
            output_is_the_uv_message_alone=False,
            differ_heading_printed=False,
            named=(),
            unwritable_said=False,
            symlink_said=False,
            repo_unchanged=False,
            fmt=Placed(True, True),
            markdown=Placed(True, True),
            stamp_hashes=(MANIFEST[FMT], MANIFEST[MARKDOWN]),
        ),
        **overrides,
    )


def refused(**overrides):
    """An install that refused before its first write: nothing placed, no stamp, repo unchanged."""
    return replace(
        installed(
            exit_code=1,
            ends_with_the_install_notice=False,
            output_is_the_uv_message_alone=True,
            repo_unchanged=True,
            fmt=None,
            markdown=None,
            stamp_hashes=(),
        ),
        **overrides,
    )


def placed(root, relative, shipped):
    path = root / relative
    if not path.is_file():
        return None
    return Placed(path.read_bytes() == shipped, os.access(path, os.X_OK))


def stamp_hashes(root):
    path = root / ".beads" / "workflow-project-setup.json"
    if not path.is_file():
        return ()
    files = json.loads(path.read_text())["files"]
    return (files.get(FMT), files.get(MARKDOWN))


def observe(root):
    before = tree_snapshot(root)

    ran = install_formatter_release(root)

    lines = ran.output.splitlines()
    return Formatted(
        exit_code=ran.exit_code,
        ends_with_the_install_notice=lines[-1:] == [LAST_LINE],
        output_is_the_uv_message_alone=ran.output == NO_UV + "\n",
        differ_heading_printed=HEADING in lines,
        named=refusal_keys(ran.output, HEADING),
        unwritable_said=UNWRITABLE in ran.output,
        symlink_said=SYMLINK in ran.output,
        repo_unchanged=tree_drift(before, tree_snapshot(root)) == (),
        fmt=placed(root, FMT, SHIPPED_FMT),
        markdown=placed(root, MARKDOWN, SHIPPED_MARKDOWN),
        stamp_hashes=stamp_hashes(root),
    )


def test_a_fresh_install_ships_script_fmt_and_its_markdown_formatter_executable_and_stamped(
    tmp_path,
):
    root = a.repo().build(tmp_path / "repo")

    got = observe(root)

    assert got == installed()


def tool_versions(text):
    return lambda start: start.with_tool_versions(text)


def no_tool_versions():
    return lambda start: start.without_tool_versions()


def holds(key, text):
    return lambda start: start.with_file_text(key, text)


def holds_executable(key, data):
    return lambda start: start.with_file_bytes(key, data).with_mode(key, 0o755)


def is_read_only(key, data):
    return lambda start: start.with_read_only_file(key, data.decode())


def links(key, target):
    return lambda start: start.with_symlink(key, target)


def is_a_read_only_directory(key):
    return lambda start: start.with_read_only_directory(key)


CASES = [
    pytest.param(
        [no_tool_versions()],
        refused(),
        id="there is no .tool-versions",
    ),
    pytest.param(
        [tool_versions("python 3.12.0\n")],
        refused(),
        id="the .tool-versions names only python",
    ),
    pytest.param(
        [tool_versions("# uv 0.11.20\n")],
        refused(),
        id="the only uv is in a comment",
    ),
    pytest.param(
        [tool_versions("python 3.12 uv\n")],
        refused(),
        id="uv is not the first field of its line",
    ),
    pytest.param(
        [tool_versions("uv\n")],
        installed(),
        id="a uv line names no version",
    ),
    pytest.param(
        [tool_versions("  uv 1.0 \n")],
        installed(),
        id="a uv line has surrounding whitespace",
    ),
    pytest.param(
        [tool_versions("python 3.12.0\nuv 0.11.20\n")],
        installed(),
        id="uv is on a later line",
    ),
    pytest.param(
        [no_tool_versions(), holds("script/context", MINE)],
        refused(
            output_is_the_uv_message_alone=False,
            differ_heading_printed=True,
            named=("script/context",),
        ),
        id="a differing script/context is refused before the missing uv is",
    ),
    pytest.param(
        [holds(FMT, MINE)],
        refused(
            output_is_the_uv_message_alone=False,
            differ_heading_printed=True,
            named=(FMT,),
            fmt=Placed(False, False),
        ),
        id="script/fmt holds the maintainer's text",
    ),
    pytest.param(
        [holds(MARKDOWN, MINE)],
        refused(
            output_is_the_uv_message_alone=False,
            differ_heading_printed=True,
            named=(MARKDOWN,),
            markdown=Placed(False, False),
        ),
        id="script/fmt.d/markdown holds the maintainer's text",
    ),
    pytest.param(
        [holds(FMT, MINE), holds(MARKDOWN, MINE)],
        refused(
            output_is_the_uv_message_alone=False,
            differ_heading_printed=True,
            named=(FMT, MARKDOWN),
            fmt=Placed(False, False),
            markdown=Placed(False, False),
        ),
        id="both hold the maintainer's text",
    ),
    pytest.param(
        [
            holds_executable(FMT, SHIPPED_FMT),
            holds_executable(MARKDOWN, SHIPPED_MARKDOWN),
        ],
        installed(),
        id="both are already identical to the release's",
    ),
    pytest.param(
        [links(FMT, "elsewhere")],
        refused(
            output_is_the_uv_message_alone=False,
            symlink_said=True,
        ),
        id="script/fmt is a symlink",
    ),
    pytest.param(
        [is_read_only(FMT, SHIPPED_FMT)],
        refused(
            output_is_the_uv_message_alone=False,
            unwritable_said=True,
            fmt=Placed(True, False),
        ),
        id="script/fmt cannot be written",
    ),
    pytest.param(
        [holds("script/fmt.d", MINE)],
        refused(output_is_the_uv_message_alone=False),
        id="script/fmt.d is a file",
    ),
    pytest.param(
        [is_a_read_only_directory("script/fmt.d")],
        refused(output_is_the_uv_message_alone=False),
        id="script/fmt.d is a directory this user cannot write",
    ),
]


@pytest.mark.parametrize("start, want", CASES)
def test_the_formatter_is_installed_or_refused_before_any_write_by_what_the_repo_already_holds(
    tmp_path, start, want
):
    builder = a.repo()
    for change in start:
        builder = change(builder)
    root = builder.build(tmp_path / "repo")

    got = observe(root)

    assert got == want


@dataclass(frozen=True)
class Upgraded:
    exit_code: int
    output: str
    stamp_release: str
    stamp_keys: tuple
    drift: tuple
    script_fmt: bool
    script_fmt_d_markdown: bool


def test_a_repo_stamped_before_script_fmt_shipped_is_restamped_without_the_formatter_keys(
    tmp_path,
):
    manifest = json.loads((RELEASE / "release.json").read_text())
    previous = BEFORE_FORMATTER
    root = a.repo().build(tmp_path / "repo")
    older = run_install(root, "--areas", API_AND_WEB_AREAS, "--release", previous)
    assert older.exit_code == 0, older.output
    before = tree_snapshot(root)

    ran = install_formatter_release(root)

    stamp = json.loads((root / ".beads" / "workflow-project-setup.json").read_text())
    assert Upgraded(
        exit_code=ran.exit_code,
        output=ran.output,
        stamp_release=stamp["release"],
        stamp_keys=tuple(stamp["files"]),
        drift=tree_drift(before, tree_snapshot(root)),
        script_fmt=(root / FMT).exists(),
        script_fmt_d_markdown=(root / MARKDOWN).exists(),
    ) == Upgraded(
        exit_code=0,
        output=f"updated from release {previous[:12]} to {RELEASE.name[:12]}\n"
        f"{WITH_FORMATTER['note']}\n"
        f"{WITH_FLAKE_GUARD['note']}\n"
        f"{manifest['note']}\n",
        stamp_release=RELEASE.name,
        stamp_keys=(
            "script/context",
            "script/decisions",
            ".beads/PRIME.md#block",
            "CLAUDE.md#block",
        ),
        drift=(
            "repo/.beads/PRIME.md",
            "repo/.beads/workflow-project-setup.json",
            "repo/CLAUDE.md",
            "repo/script/context",
            "repo/script/decisions",
        ),
        script_fmt=False,
        script_fmt_d_markdown=False,
    )


NO_GLOBAL_GIT_CONFIG = {"GIT_CONFIG_GLOBAL": "/dev/null", "GIT_CONFIG_NOSYSTEM": "1"}
SCP_ORIGIN = "git@github.com:me/shop.git"


def without_uv(origin):
    """A git repo with no .beads and no .tool-versions, with the git origin when given."""
    start = a.repo().without_beads_dir().with_git_repo().without_tool_versions()
    return (
        start if origin is None else start.with_git_config("remote.origin.url", origin)
    )


@dataclass(frozen=True)
class NoUvOnTheBeadsPath:
    exit_code: int
    output: str
    repo_unchanged: bool
    bd_calls: tuple


@pytest.mark.parametrize(
    ("origin", "message"),
    [
        pytest.param(
            SCP_ORIGIN, NO_UV, id="the backup plan is answered, so uv is the refusal"
        ),
        pytest.param(
            None,
            "install: {root} has no git origin to back up to; "
            "pass --remote <url|skip>; nothing was written",
            id="the backup plan asks, which is refused before uv is checked",
        ),
    ],
)
def test_a_missing_uv_on_the_beads_path_is_refused_after_the_plans_and_before_any_bd_call(
    tmp_path, origin, message
):
    root = without_uv(origin).build(tmp_path / "repo")
    env = {**fake_bd_env(tmp_path, shared_home(tmp_path)), **NO_GLOBAL_GIT_CONFIG}
    before = tree_snapshot(root)

    ran = install_formatter_release(root, "--prefix", "sh", env=env)

    calls = bd_calls_path(tmp_path)
    assert NoUvOnTheBeadsPath(
        exit_code=ran.exit_code,
        output=ran.output,
        repo_unchanged=tree_drift(before, tree_snapshot(root)) == (),
        bd_calls=tuple(calls.read_text().splitlines()) if calls.exists() else (),
    ) == NoUvOnTheBeadsPath(
        exit_code=1,
        output=message.format(root=root) + "\n",
        repo_unchanged=True,
        bd_calls=(),
    )
