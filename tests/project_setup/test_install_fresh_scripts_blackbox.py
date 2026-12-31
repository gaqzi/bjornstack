"""Black-box tests of script/install on a fresh repo that already has a script/context or script/decisions of its own.

Black-box only, with no unit layer beneath it: the installer is a sh script
with no functions to call, so its one entry point is the command line. Each
case builds a bd init repo with no stamp, puts text at script/context and/or
script/decisions, runs the installer against the real shipped release, and
reads the repo back as one Fresh state.

On an unstamped repo an existing script that differs from the release's is
the maintainer's, so the installer refuses before it writes anything, naming
the keys. An existing script identical to the release's is allowed. The
cases are a table over which scripts differ plus the identical one: the rule
is one check over two keys, a row per combination. Two individual tests
follow: an install whose copy of a script fails leaves no stamp, because the
stamp is written last, and a read-only PRIME.md on a fresh repo is refused
before any script is written.

The release's own script text is read from the shipped release, not written
here: that file is the oracle the identical case is compared against.
"""

import os
from dataclasses import dataclass, replace

import pytest

from project_setup import a
from project_setup.a.repo import MANAGED_FILES
from project_setup.installer import install_with_areas
from project_setup.readback import (
    managed_snapshot,
    refusal_keys,
    snapshot_drift,
    text_of,
)
from project_setup.scripts import release_dir

RELEASE = release_dir()
SHIPPED_CONTEXT = (RELEASE / "files" / "script" / "context").read_text()
SHIPPED_DECISIONS = (RELEASE / "files" / "script" / "decisions").read_text()
HEADING = f"refusing: these already exist and differ from release {RELEASE.name[:12]}:"
MINE = "echo mine"
CONTEXT, DECISIONS = "script/context", "script/decisions"
# the current release writes nothing where an older one kept its records
ALL_MANAGED = tuple(
    sorted(path for path in MANAGED_FILES if "workflow-project" not in path)
)


@dataclass(frozen=True)
class Fresh:
    exit_code: int
    refusal_printed: bool
    named: tuple
    output_echoes_the_scripts: bool
    must_be_writable_said: bool
    must_be_regular_said: bool
    nothing_written_said: bool
    rewritten: tuple
    new_tmp_entries: tuple
    stamp_file: bool
    areas_file: bool
    prime_md: bool
    claude_md_unchanged: bool
    script_context: object
    script_decisions: object


def fresh(**overrides):
    """A fresh repo holding only its own script/context after an install that refused naming it."""
    return replace(
        Fresh(
            exit_code=1,
            refusal_printed=True,
            named=(CONTEXT,),
            output_echoes_the_scripts=False,
            must_be_writable_said=False,
            must_be_regular_said=False,
            nothing_written_said=False,
            rewritten=(),
            new_tmp_entries=(),
            stamp_file=False,
            areas_file=False,
            prime_md=False,
            claude_md_unchanged=True,
            script_context=MINE,
            script_decisions=None,
        ),
        **overrides,
    )


def installed_over(**overrides):
    """A fresh repo after an install that went ahead: the release's scripts, stamp, areas and PRIME.md written."""
    return fresh(
        exit_code=0,
        refusal_printed=False,
        named=(),
        rewritten=ALL_MANAGED,
        stamp_file=True,
        areas_file=True,
        prime_md=True,
        claude_md_unchanged=False,
        script_context=SHIPPED_CONTEXT,
        script_decisions=SHIPPED_DECISIONS,
        **overrides,
    )


def observe(root):
    claude_before = text_of(root / "CLAUDE.md")
    before = managed_snapshot(root)

    ran = install_with_areas(root)

    rewritten, new_tmp_entries = snapshot_drift(before, managed_snapshot(root))
    return Fresh(
        exit_code=ran.exit_code,
        refusal_printed=HEADING in ran.output.splitlines(),
        named=refusal_keys(ran.output, HEADING),
        output_echoes_the_scripts=MINE in ran.output,
        must_be_writable_said="must be writable by this user; nothing was written"
        in ran.output,
        must_be_regular_said="must be a regular file this user can read and write"
        in ran.output,
        nothing_written_said="; nothing was written" in ran.output,
        rewritten=rewritten,
        new_tmp_entries=new_tmp_entries,
        stamp_file=(root / ".bjornstack" / "project-setup.json").exists(),
        areas_file=(root / ".bjornstack" / "project-areas.json").exists(),
        prime_md=(root / ".beads" / "PRIME.md").exists(),
        claude_md_unchanged=text_of(root / "CLAUDE.md") == claude_before,
        script_context=text_of(root / "script" / "context"),
        script_decisions=text_of(root / "script" / "decisions"),
    )


def holds(key, text):
    return lambda start: start.with_file_text(key, text)


def holds_read_only(key, text):
    return lambda start: start.with_read_only_file(key, text)


def is_a_directory(key):
    return lambda start: start.with_directory(key)


def is_a_fifo(key):
    return lambda start: start.with_fifo(key)


CASES = [
    pytest.param(
        [holds(CONTEXT, MINE)],
        fresh(),
        id="script/context holds the maintainer's text",
    ),
    pytest.param(
        [holds(DECISIONS, MINE)],
        fresh(named=(DECISIONS,), script_context=None, script_decisions=MINE),
        id="script/decisions holds the maintainer's text",
    ),
    pytest.param(
        [holds(CONTEXT, MINE), holds(DECISIONS, MINE)],
        fresh(named=(CONTEXT, DECISIONS), script_decisions=MINE),
        id="both scripts hold the maintainer's text",
    ),
    pytest.param(
        [holds(CONTEXT, MINE), holds_read_only(".beads/PRIME.md", "maintainer text\n")],
        fresh(
            refusal_printed=False,
            named=(),
            prime_md=True,
            must_be_writable_said=True,
            nothing_written_said=True,
        ),
        id="a differing script/context and a read-only PRIME.md are refused as unwritable, not as differing",
    ),
    pytest.param(
        [is_a_directory(CONTEXT)],
        fresh(script_context=None),
        id="script/context is a directory",
    ),
    pytest.param(
        [is_a_fifo(CONTEXT)],
        fresh(script_context=None),
        id="script/context is a FIFO, which must not be read",
    ),
    pytest.param(
        [holds_read_only(".bjornstack/project-areas.json", "maintainer areas\n")],
        fresh(
            refusal_printed=False,
            named=(),
            areas_file=True,
            must_be_regular_said=True,
            nothing_written_said=True,
            script_context=None,
        ),
        id="the areas file is read-only",
    ),
    pytest.param(
        [is_a_directory(".bjornstack/project-areas.json")],
        fresh(
            refusal_printed=False,
            named=(),
            areas_file=True,
            must_be_regular_said=True,
            nothing_written_said=True,
            script_context=None,
        ),
        id="the areas file is a directory",
    ),
    pytest.param(
        [is_a_directory(".beads/workflow-project-areas.json")],
        fresh(
            refusal_printed=False,
            named=(),
            must_be_regular_said=True,
            nothing_written_said=True,
            script_context=None,
        ),
        id="the areas file at the old path is a directory",
    ),
    pytest.param(
        [is_a_directory(".beads/PRIME.md")],
        fresh(
            refusal_printed=False,
            named=(),
            prime_md=True,
            must_be_regular_said=True,
            nothing_written_said=True,
            script_context=None,
        ),
        id="PRIME.md is a directory",
    ),
    pytest.param(
        [is_a_fifo(".beads/PRIME.md")],
        fresh(
            refusal_printed=False,
            named=(),
            prime_md=True,
            must_be_regular_said=True,
            nothing_written_said=True,
            script_context=None,
        ),
        id="PRIME.md is a FIFO, which must not be opened",
    ),
    pytest.param(
        [holds(CONTEXT, SHIPPED_CONTEXT)],
        installed_over(),
        id="script/context is identical to the release's",
        marks=pytest.mark.slow,
    ),
]


@pytest.mark.parametrize("scripts, want", CASES)
def test_an_existing_script_that_differs_from_the_release_refuses_the_install_and_one_that_matches_does_not(
    tmp_path,
    scripts,
    want,
):
    start = a.repo().with_script_dir()
    for place in scripts:
        start = place(start)
    root = start.build(tmp_path / "repo")

    got = observe(root)

    assert got == want


def test_an_unreadable_and_unwritable_prime_md_is_refused_as_unwritable_with_nothing_written(
    tmp_path,
):
    root = (
        a.repo()
        .with_file_text(".beads/PRIME.md", "maintainer text\n")
        .build(tmp_path / "repo")
    )
    (root / ".beads" / "PRIME.md").chmod(0o000)

    got = observe(root)

    assert got == fresh(
        refusal_printed=False,
        named=(),
        prime_md=True,
        must_be_writable_said=True,
        nothing_written_said=True,
        script_context=None,
    )


@dataclass(frozen=True)
class FailedCopy:
    failed: bool
    stamp_file: bool
    areas_file: bool


@pytest.mark.slow
def test_an_install_whose_copy_of_a_script_fails_leaves_no_stamp_because_the_stamp_is_written_last(
    tmp_path,
):
    root = (
        a.repo()
        .with_read_only_script_dir_holding(CONTEXT, SHIPPED_CONTEXT)
        .build(tmp_path / "repo")
    )

    try:
        ran = install_with_areas(root)
    finally:
        os.chmod(root / "script", 0o755)

    assert FailedCopy(
        ran.exit_code != 0,
        (root / ".bjornstack" / "project-setup.json").exists(),
        (root / ".bjornstack" / "project-areas.json").exists(),
    ) == FailedCopy(True, False, False)


@dataclass(frozen=True)
class ReadOnlyPrime:
    exit_code: int
    must_be_writable_said: bool
    script_context: object
    script_decisions: object
    stamp_file: bool


def test_a_read_only_prime_md_on_a_fresh_repo_refuses_the_install_before_any_script_is_written(
    tmp_path,
):
    root = (
        a.repo()
        .with_read_only_file(".beads/PRIME.md", "maintainer text\n")
        .build(tmp_path / "repo")
    )

    ran = install_with_areas(root)

    assert ReadOnlyPrime(
        ran.exit_code,
        "must be writable by this user; nothing was written" in ran.output,
        text_of(root / "script" / "context"),
        text_of(root / "script" / "decisions"),
        (root / ".bjornstack" / "project-setup.json").exists(),
    ) == ReadOnlyPrime(1, True, None, None, False)
