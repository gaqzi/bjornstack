"""Black-box tests of script/install on a repo whose release-managed files were edited by hand.

Black-box only, with no unit layer beneath it: the installer is a sh script
with no functions to call, so its one entry point is the command line. Each
case writes a release chain (R1 <- R2 <- R3, only R2 migrates) into the
test's tmp dir, builds a repo stamped at R1 without using the installer,
changes what the case is about as a start-state step, runs the installer
through PROJECT_SETUP_RELEASES, and reads the repo back as one Edit.

On a stamped repo the installer hashes script/context, script/decisions and
the two marked blocks (".beads/PRIME.md#block", "CLAUDE.md#block") and
compares them with the stamp's files map before it walks the chain or runs
any migration. The cases are two tables, one over the Edit state and one
over a Kept state, plus four individual tests:

- refused: each edit to a checked key, a missing or malformed stamp map, a
  missing file; exit 1, the keys named, nothing run (a table).
- kept: edits to what the repo owns (text outside the blocks,
  script/local/*, the areas file) are never compared and survive an update
  (a table).
- an untouched repo at an older release is updated with no refusal (the
  invariant).
- an edited file's contents are never echoed.
- a repo installed by the real shipped release passes the check.
- Latin-1 text outside an intact block is not an edit in a UTF-8 locale.

The cases are few because the check is one rule over four keys: a row per
kind of mismatch, not per key times kind. The lower layers have nothing to
pin: the installer is a script, so there is no unit under this file.
"""

import json
from dataclasses import dataclass, replace

import pytest

from project_setup import a
from project_setup.a.release_chain import (
    OPEN_MARKER,
    child_of_the_real_release,
    claude_block_of,
    context_of,
    decisions_of,
    marked,
    prime_block_of,
)
from project_setup.a.repo import claude_md_around, prime_md_around
from project_setup.installer import (
    API_AND_WEB_AREAS,
    install_with_areas,
    run_install_on_chain,
)
from project_setup.readback import migrated, refusal_keys, stamp_release, text_of

pytestmark = pytest.mark.slow

REFUSAL = "refusing: these differ from release R1:"
CONTEXT, DECISIONS = "script/context", "script/decisions"
PRIME_PATH, CLAUDE_PATH = ".beads/PRIME.md", "CLAUDE.md"
PRIME, CLAUDE = ".beads/PRIME.md#block", "CLAUDE.md#block"
ALL_KEYS = (PRIME, CLAUDE, CONTEXT, DECISIONS)
STAMP_PATH = ".beads/workflow-project-setup.json"
SECRET = "distinctive-secret-7f3a"


@dataclass(frozen=True)
class Edit:
    exit_code: int
    refusal_printed: bool
    differing: tuple
    migrated: object
    stamp_release: str


def edit(**overrides):
    """An untouched repo at R1 after an install: updated to R3, R2's migration run."""
    return replace(
        Edit(
            exit_code=0,
            refusal_printed=False,
            differing=(),
            migrated="R2\n",
            stamp_release="R3",
        ),
        **overrides,
    )


def refused(*keys):
    """A repo at R1 after an install that refused naming exactly keys: exit 1, nothing run."""
    return edit(
        exit_code=1,
        refusal_printed=True,
        differing=tuple(sorted(keys)),
        migrated=None,
        stamp_release="R1",
    )


def chain_of(tmp_path):
    return a.release_chain().with_migration("R2").build(tmp_path / "releases")


def observe(root, chain):
    ran = run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS)

    return Edit(
        exit_code=ran.exit_code,
        refusal_printed=REFUSAL in ran.output.splitlines(),
        differing=refusal_keys(ran.output, REFUSAL),
        migrated=migrated(root),
        stamp_release=stamp_release(root),
    )


R1_FILES = {
    CONTEXT: context_of("R1"),
    DECISIONS: decisions_of("R1"),
}
LOCAL_LINE = "echo local\n"


def appended_to_script(relative, text):
    return lambda repo: repo.with_file_text(relative, R1_FILES[relative] + text)


def inside_prime_block(text):
    return lambda repo: repo.with_file_text(
        PRIME_PATH, prime_md_around(prime_block_of("R1") + text)
    )


def inside_claude_block(text):
    return lambda repo: repo.with_file_text(
        CLAUDE_PATH, claude_md_around(claude_block_of("R1") + text)
    )


def without_closing_marker_in_prime(repo):
    return repo.with_file_text(PRIME_PATH, f"{OPEN_MARKER}\n{prime_block_of('R1')}")


def removed(relative):
    return lambda repo: repo.without_file(relative)


def stamp_without_files(repo):
    return repo.with_file_text(STAMP_PATH, json.dumps({"release": "R1"}) + "\n")


def stamp_with_malformed_files(repo):
    stamp = {"release": "R1", "files": {key: 5 for key in ALL_KEYS}}
    return repo.with_file_text(STAMP_PATH, json.dumps(stamp) + "\n")


def nul_hidden_at_the_end_of_the_prime_block(repo):
    """A NUL and text after the block's last line: awk reads that line as cut at the NUL."""
    return repo.with_file_text(
        PRIME_PATH,
        prime_md_around(prime_block_of("R1").removesuffix("\n") + "\0" + LOCAL_LINE),
    )


def nul_hidden_at_the_end_of_the_claude_block(repo):
    return repo.with_file_text(
        CLAUDE_PATH,
        claude_md_around(claude_block_of("R1").removesuffix("\n") + "\0" + LOCAL_LINE),
    )


def both_scripts_edited(repo):
    return appended_to_script(DECISIONS, LOCAL_LINE)(
        appended_to_script(CONTEXT, LOCAL_LINE)(repo)
    )


def test_an_untouched_repo_at_an_older_release_is_updated_with_no_refusal(tmp_path):
    chain = chain_of(tmp_path)
    root = a.repo().with_release_installed(chain, "R1").build(tmp_path / "repo")

    got = observe(root, chain)

    assert got == edit()


EDITS = [
    pytest.param(
        appended_to_script(CONTEXT, LOCAL_LINE),
        (CONTEXT,),
        id="script/context has a line appended",
    ),
    pytest.param(
        appended_to_script(DECISIONS, LOCAL_LINE),
        (DECISIONS,),
        id="script/decisions has a line appended",
    ),
    pytest.param(
        both_scripts_edited,
        (CONTEXT, DECISIONS),
        id="script/context and script/decisions are both edited",
    ),
    pytest.param(
        inside_prime_block("Run fmt first.\n"),
        (PRIME,),
        id="a line is added inside the PRIME.md block",
    ),
    pytest.param(
        inside_claude_block("Run fmt first.\n"),
        (CLAUDE,),
        id="a line is added inside the CLAUDE.md block",
    ),
    pytest.param(
        without_closing_marker_in_prime,
        (PRIME,),
        id="the closing marker is deleted from PRIME.md",
    ),
    pytest.param(removed(PRIME_PATH), (PRIME,), id="PRIME.md is missing"),
    pytest.param(stamp_without_files, ALL_KEYS, id="the stamp has no files map"),
    pytest.param(
        stamp_with_malformed_files,
        ALL_KEYS,
        id="the stamp's files map holds numbers, not hashes",
    ),
    pytest.param(
        nul_hidden_at_the_end_of_the_prime_block,
        (PRIME,),
        id="a NUL and text are hidden at the end of the PRIME.md block",
    ),
    pytest.param(
        nul_hidden_at_the_end_of_the_claude_block,
        (CLAUDE,),
        id="a NUL and text are hidden at the end of the CLAUDE.md block",
    ),
]


@pytest.mark.parametrize("change, keys", EDITS)
def test_a_release_managed_file_that_differs_from_its_release_is_refused_naming_it_and_nothing_runs(
    tmp_path,
    change,
    keys,
):
    chain = chain_of(tmp_path)
    root = change(a.repo().with_release_installed(chain, "R1")).build(tmp_path / "repo")

    got = observe(root, chain)

    assert got == refused(*keys)


def local_context_script(repo):
    return repo.with_file_text("script/local/context.py", "CONTEXT_EPIC_DESIGN=0\n")


WITH_OPS = a.areas().with_area("api").with_area("web").with_area("ops").text()


def areas_with_ops(repo):
    return repo.with_file_text(".beads/workflow-project-areas.json", WITH_OPS)


def text_after_the_prime_block(repo):
    return repo.with_file_text(
        PRIME_PATH,
        prime_md_around(prime_block_of("R1")) + "Label infra work area:ops.\n",
    )


KEPT = [
    pytest.param(
        PRIME_PATH,
        text_after_the_prime_block,
        marked(prime_block_of("R3")) + "Label infra work area:ops.\n",
        id="text after the PRIME.md block",
    ),
    pytest.param(
        "script/local/context.py",
        local_context_script,
        "CONTEXT_EPIC_DESIGN=0\n",
        id="a script/local/context.py",
    ),
    pytest.param(
        ".beads/workflow-project-areas.json",
        areas_with_ops,
        WITH_OPS,
        id="an area added to the areas file",
    ),
]


@dataclass(frozen=True)
class Kept:
    exit_code: int
    stamp_release: str
    text: object


@pytest.mark.parametrize("relative, change, text", KEPT)
def test_an_edit_to_what_the_repo_owns_is_not_compared_and_survives_the_update(
    tmp_path, relative, change, text
):
    chain = chain_of(tmp_path)
    root = change(a.repo().with_release_installed(chain, "R1")).build(tmp_path / "repo")

    ran = run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS)

    assert Kept(ran.exit_code, stamp_release(root), text_of(root / relative)) == Kept(
        0, "R3", text
    )


def test_an_edited_file_is_refused_without_echoing_its_contents(tmp_path):
    chain = chain_of(tmp_path)
    root = appended_to_script(CONTEXT, f"echo {SECRET}\n")(
        a.repo().with_release_installed(chain, "R1")
    ).build(tmp_path / "repo")

    ran = run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS)

    assert (ran.exit_code, SECRET in ran.output) == (1, False)


@dataclass(frozen=True)
class RealInstall:
    installed_exit_code: int
    updated_exit_code: int
    stamp_release: str


def test_a_repo_installed_by_the_real_shipped_release_passes_the_check_and_is_updated(
    tmp_path,
):
    root = a.repo().build(tmp_path / "repo")
    installed = install_with_areas(root)
    chain = tmp_path / "releases"
    chain.mkdir()
    child_of_the_real_release(chain)

    updated = run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS)

    assert RealInstall(
        installed.exit_code, updated.exit_code, stamp_release(root)
    ) == RealInstall(0, 0, "child")


LATIN_1_LINE = "caf\xe9 outside the block\n".encode("latin-1")


def test_latin_1_text_outside_an_intact_block_is_not_an_edit_even_in_a_utf_8_locale(
    tmp_path,
):
    chain = chain_of(tmp_path)
    root = (
        a.repo()
        .with_release_installed(chain, "R1")
        .with_file_bytes(
            CLAUDE_PATH, claude_md_around(claude_block_of("R1")).encode() + LATIN_1_LINE
        )
        .build(tmp_path / "repo")
    )

    ran = run_install_on_chain(
        root, chain, "--areas", API_AND_WEB_AREAS, env={"LC_ALL": "en_US.UTF-8"}
    )

    assert Kept(
        ran.exit_code,
        stamp_release(root),
        (root / "CLAUDE.md").read_bytes().endswith(LATIN_1_LINE),
    ) == Kept(0, "R3", True)


def test_an_edited_file_on_a_repo_stamped_with_an_invalid_release_name_is_refused_as_an_unrecognised_release(
    tmp_path,
):
    chain = chain_of(tmp_path)
    root = (
        a.repo()
        .with_foreign_release_installed("not a release")
        .with_file_text(CONTEXT, "echo edited\n")
        .build(tmp_path / "repo")
    )

    ran = run_install_on_chain(root, chain, "--areas", API_AND_WEB_AREAS)

    assert (ran.exit_code, ran.output) == (
        1,
        "refusing: these differ from an unrecognised release:\nscript/context\n",
    )
