"""script/install moving what it keeps in a project from .beads/ to .bjornstack/.

Black-box only, with no unit layer beneath it: the installer is a sh script
with no functions to call. The start state is a repo the installer set up at
the last release that kept its files under .beads/, with an areas file written
by hand, so that "byte for byte" is not what jq would print anyway. The
update is the current release, run as /bjornstack:project-setup update runs
it.
"""

import json
import subprocess
from dataclasses import dataclass, replace

import pytest

from project_setup import a
from project_setup.installer import run_install
from project_setup.readback import (
    lines_equal,
    mode_of,
    refusal_keys,
    text_of,
    tree_drift,
    tree_snapshot,
)
from project_setup.scripts import env_with_first_on_path, release_dir
from project_setup.shims import command_failing_on, mv_failing_on_calls

pytestmark = pytest.mark.slow

BEFORE = "590baeff753acc1fa286f4fcdc03ca58c99f70b369092d404979174546e0f1e1"
CURRENT = release_dir().name

OLD_AREAS = ".beads/workflow-project-areas.json"
OLD_STAMP = ".beads/workflow-project-setup.json"
NEW_AREAS = ".bjornstack/project-areas.json"
NEW_STAMP = ".bjornstack/project-setup.json"
RECORDS = (OLD_AREAS, OLD_STAMP, NEW_AREAS, NEW_STAMP)
MARKED = (".beads/PRIME.md", "CLAUDE.md")

AREAS = '{"areas":{"billing":{"loads":[],"rules":[],"dirs":["src/billing/"]}}}\n'
# the same document as a maintainer might type it: other bytes than AREAS, and
# than what jq would print
HAND_WRITTEN = (
    '{"areas": {"billing": {"dirs": ["src/billing/"], "rules": [], "loads": []}}}\n'
)
CHECKS = '[[exempt]]\npath = "a"\nchecks = ["size"]\nwhy = "b"\n'


def set_up_repo():
    return (
        a.repo()
        .with_release_set_up(BEFORE, AREAS)
        .with_file_text(OLD_AREAS, HAND_WRITTEN)
        .with_own_notes_above_prime_block()
        .with_file_text(".bjornstack/checks.toml", CHECKS)
    )


def update(root, *args, env=None):
    return run_install(root, "--areas", AREAS, *args, env=env)


def outside_blocks(text, owner):
    """The lines that are not in owner's marked block, markers left out."""
    before, _, rest = text.partition(f"<!-- {owner}:project-setup -->\n")
    _, _, after = rest.partition(f"<!-- /{owner}:project-setup -->\n")
    return before + after


def block_count(text, owner):
    return (
        lines_equal(text, f"<!-- {owner}:project-setup -->"),
        lines_equal(text, f"<!-- /{owner}:project-setup -->"),
    )


@dataclass(frozen=True)
class Moved:
    exit_code: int
    records: tuple
    areas: str
    stamp_release: str
    new_blocks: tuple
    old_blocks: tuple
    lines_outside_kept: tuple
    checks: str


def moved(**overrides):
    return replace(
        Moved(
            exit_code=0,
            records=(NEW_AREAS, NEW_STAMP),
            areas=HAND_WRITTEN,
            stamp_release=CURRENT,
            new_blocks=((1, 1), (1, 1)),
            old_blocks=((0, 0), (0, 0)),
            lines_outside_kept=(True, True),
            checks=CHECKS,
        ),
        **overrides,
    )


def release_in(path):
    text = text_of(path)
    return None if text is None else json.loads(text)["release"]


def marked_texts(root):
    return tuple((root / path).read_text() for path in MARKED)


def records_of(root):
    return tuple(path for path in RECORDS if (root / path).exists())


def observe(root, before, ran):
    """The repo after the run ran, where before holds marked_texts of the set-up repo."""
    after = marked_texts(root)
    return Moved(
        exit_code=ran.exit_code,
        records=records_of(root),
        areas=text_of(root / NEW_AREAS),
        stamp_release=release_in(root / NEW_STAMP),
        new_blocks=tuple(block_count(text, "bjornstack") for text in after),
        old_blocks=tuple(block_count(text, "workflow") for text in after),
        lines_outside_kept=tuple(
            outside_blocks(old, "workflow") == outside_blocks(new, "bjornstack")
            for old, new in zip(before, after)
        ),
        checks=text_of(root / ".bjornstack" / "checks.toml"),
    )


def test_an_update_moves_the_areas_file_and_the_stamp_and_renames_the_blocks(tmp_path):
    root = set_up_repo().build(tmp_path / "repo")
    before = marked_texts(root)

    ran = update(root)

    assert observe(root, before, ran) == moved()


def test_the_release_before_still_writes_the_old_names(tmp_path):
    root = a.repo().with_release_set_up(BEFORE, AREAS).build(tmp_path / "repo")

    prime, claude = marked_texts(root)

    assert (
        records_of(root),
        block_count(prime, "workflow"),
        block_count(claude, "workflow"),
    ) == ((OLD_AREAS, OLD_STAMP), (1, 1), (1, 1))


def test_the_update_names_both_old_and_new_paths_and_what_to_change_by_hand(tmp_path):
    root = set_up_repo().build(tmp_path / "repo")

    output = update(root).output

    by_hand = (
        "Anything else in the project that reads an old path, such as a lint"
        " rule, a script/local hook or a test, has to be changed by hand."
    )
    assert [text for text in (*RECORDS, by_hand) if text not in output] == []


def test_the_updated_script_context_reads_the_moved_areas_file(tmp_path, fake_bin):
    root = set_up_repo().build(tmp_path / "repo")
    update(root)
    records = tmp_path / "records"
    decision = (
        a.decision()
        .with_id("rb-d1")
        .with_title("Amounts are stored in cents")
        .with_labels("area:billing")
        .accepted()
    )
    records.write_text(a.jsonl(decision.build()))

    ran = subprocess.run(
        ["script/context", "--area", "billing"],
        cwd=root,
        env=env_with_first_on_path(fake_bin, BD_FAKE_RECORDS=str(records)),
        capture_output=True,
        text=True,
        check=False,
    )

    assert (ran.returncode, ran.stdout.splitlines()[:3]) == (
        0,
        ["━━ Decisions for: billing", "", "rb-d1  Amounts are stored in cents"],
    )


@pytest.mark.parametrize(
    "repo, held, both",
    [
        pytest.param(
            set_up_repo, NEW_AREAS, (OLD_AREAS, NEW_AREAS), id="two areas files"
        ),
        pytest.param(set_up_repo, NEW_STAMP, (OLD_STAMP, NEW_STAMP), id="two stamps"),
        pytest.param(
            lambda: a.repo().with_file_text(OLD_AREAS, AREAS),
            NEW_AREAS,
            (OLD_AREAS, NEW_AREAS),
            id="two areas files in a repo never set up",
        ),
    ],
)
def test_a_record_at_both_places_is_refused_naming_both_and_nothing_changes(
    tmp_path, repo, held, both
):
    root = repo().with_file_text(held, AREAS).build(tmp_path / "repo")
    before = tree_snapshot(root)

    ran = update(root)

    assert (
        ran.exit_code,
        [path for path in both if path not in ran.output],
        tree_drift(before, tree_snapshot(root)),
    ) == (1, [], ())


def test_a_bjornstack_that_is_a_link_is_refused_by_name_and_nothing_is_written(
    tmp_path,
):
    (tmp_path / "outside").mkdir()
    root = (
        a.repo()
        .with_symlink(".bjornstack", tmp_path / "outside")
        .build(tmp_path / "repo")
    )
    before = tree_snapshot(root)

    ran = update(root)

    assert (
        ran.exit_code,
        f"{root}/.bjornstack is a symlink" in ran.output,
        tree_drift(before, tree_snapshot(root)),
    ) == (1, True, ())


def test_a_bjornstack_that_is_a_file_is_refused_by_name_and_nothing_is_written(
    tmp_path,
):
    root = a.repo().with_file_text(".bjornstack", "notes\n").build(tmp_path / "repo")
    before = tree_snapshot(root)

    ran = update(root)

    assert (
        ran.exit_code,
        f"{root}/.bjornstack is not a directory" in ran.output,
        tree_drift(before, tree_snapshot(root)),
    ) == (1, True, ())


def test_a_bjornstack_that_cannot_be_written_to_is_refused_by_name_and_nothing_moves(
    tmp_path,
):
    root = (
        set_up_repo()
        .with_read_only_directory(".bjornstack")
        .build(tmp_path / "repo")
    )
    before = tree_snapshot(root)

    try:
        ran = update(root)
    finally:
        (root / ".bjornstack").chmod(0o755)

    assert (ran.exit_code, ".bjornstack/ is not writable" in ran.output) == (1, True)
    assert tree_drift(before, tree_snapshot(root)) == (f"{root.name}/.bjornstack",)


def test_a_second_update_says_it_is_already_at_the_release_and_writes_nothing(
    tmp_path,
):
    root = set_up_repo().build(tmp_path / "repo")
    update(root)
    before = tree_snapshot(root)

    ran = update(root)

    assert (ran.exit_code, ran.output, tree_drift(before, tree_snapshot(root))) == (
        0,
        f"already at release {CURRENT[:12]}\n",
        (),
    )


def test_an_old_block_edited_by_hand_is_refused_and_nothing_moves(tmp_path):
    root = set_up_repo().build(tmp_path / "repo")
    claude = root / "CLAUDE.md"
    claude.write_text(
        claude.read_text().replace("## BEADS WITH DECISIONS", "## MY OWN HEADING")
    )
    before = tree_snapshot(root)

    ran = update(root)

    assert (
        ran.exit_code,
        refusal_keys(ran.output, f"refusing: these differ from release {BEFORE[:12]}:"),
        tree_drift(before, tree_snapshot(root)),
    ) == (1, ("CLAUDE.md#block",), ())


def scripts_of(root):
    return tuple(
        (root / path).read_bytes() for path in ("script/context", "script/decisions")
    )


FAILURES = {
    "CLAUDE.md cannot be replaced": lambda tmp: mv_failing_on_calls(
        tmp, ("*/CLAUDE.md", 1)
    ),
    "the new stamp cannot be written": lambda tmp: mv_failing_on_calls(
        tmp, (f"*/{NEW_STAMP}", 1)
    ),
    "the old stamp cannot be removed": lambda tmp: command_failing_on(
        tmp, "rm", f"*/{OLD_STAMP}"
    ),
}


@dataclass(frozen=True)
class Failed:
    exit_code: int
    records: tuple
    areas: str
    stamp_release: str
    scripts_kept: bool
    blocks_kept: bool


@pytest.mark.parametrize("failure", FAILURES)
def test_a_failed_update_leaves_the_records_scripts_and_blocks_as_before(
    tmp_path, failure
):
    root = set_up_repo().build(tmp_path / "repo")
    scripts, blocks = scripts_of(root), marked_texts(root)

    ran = update(root, env=FAILURES[failure](tmp_path))

    assert Failed(
        exit_code=ran.exit_code,
        records=records_of(root),
        areas=text_of(root / OLD_AREAS),
        stamp_release=release_in(root / OLD_STAMP),
        scripts_kept=scripts_of(root) == scripts,
        blocks_kept=marked_texts(root) == blocks,
    ) == Failed(1, (OLD_AREAS, OLD_STAMP), HAND_WRITTEN, BEFORE, True, True)


@pytest.mark.parametrize("failure", FAILURES)
def test_an_update_run_again_after_a_failed_one_moves_the_files(tmp_path, failure):
    root = set_up_repo().build(tmp_path / "repo")
    before = marked_texts(root)
    update(root, env=FAILURES[failure](tmp_path))

    ran = update(root)

    assert observe(root, before, ran) == moved()


def areas_in(path):
    text = text_of(path)
    return None if text is None else json.loads(text)


def fresh_repo():
    return a.repo()


def hand_written_repo():
    return a.repo().with_file_text(OLD_AREAS, HAND_WRITTEN)


@dataclass(frozen=True)
class Installed:
    exit_code: int
    records: tuple
    areas: object


def installed():
    return Installed(0, (NEW_AREAS, NEW_STAMP), json.loads(AREAS))


@pytest.mark.parametrize(
    "repo",
    [
        pytest.param(fresh_repo, id="a new project"),
        pytest.param(hand_written_repo, id="an areas file written by hand"),
    ],
)
def test_an_install_keeps_its_files_under_bjornstack_only(tmp_path, repo):
    root = repo().build(tmp_path / "repo")

    ran = run_install(root, "--areas", AREAS)

    assert (
        Installed(ran.exit_code, records_of(root), areas_in(root / NEW_AREAS))
        == installed()
    )


@pytest.mark.parametrize("held", [OLD_AREAS, NEW_AREAS])
def test_an_install_keeps_the_mode_of_the_areas_file_it_found(tmp_path, held):
    root = a.repo().with_file_text(held, HAND_WRITTEN).build(tmp_path / "repo")
    (root / held).chmod(0o600)

    ran = run_install(root, "--areas", AREAS)

    assert (ran.exit_code, mode_of(root / NEW_AREAS)) == (0, "-rw-------")


OTHER_AREAS = AREAS.replace("src/billing/", "src/pay/")
NO_AREAS_OWNED = '{"areas":{},"owner":"me"}\n'


@pytest.mark.parametrize(
    "path, held, release",
    [
        pytest.param(OLD_AREAS, OTHER_AREAS, (), id="other areas"),
        pytest.param(NEW_AREAS, OTHER_AREAS, (), id="other areas at the new path"),
        pytest.param(
            NEW_AREAS,
            OTHER_AREAS,
            ("--release", BEFORE),
            id="other areas at the new path, installing the release before",
        ),
        pytest.param(
            OLD_AREAS, NO_AREAS_OWNED, (), id="no areas but a field --areas lacks"
        ),
        pytest.param(OLD_AREAS, '{"areas":{}}\n[]\n', (), id="two documents"),
        pytest.param(OLD_AREAS, "not json\n", (), id="not JSON"),
        pytest.param(OLD_AREAS, "", (), id="zero bytes"),
    ],
)
def test_an_install_over_a_hand_written_areas_file_that_differs_is_refused_by_name(
    tmp_path, path, held, release
):
    root = a.repo().with_file_text(path, held).build(tmp_path / "repo")
    before = tree_snapshot(root)

    ran = run_install(root, "--areas", AREAS, *release)

    assert (
        ran.exit_code,
        f"{path} differs from the areas given" in ran.output,
        tree_drift(before, tree_snapshot(root)),
    ) == (1, True, ())


def test_the_release_before_refuses_an_areas_path_that_is_not_a_file_without_reading_it(
    tmp_path,
):
    root = a.repo().with_directory(NEW_AREAS).build(tmp_path / "repo")
    before = tree_snapshot(root)

    ran = run_install(root, "--areas", AREAS, "--release", BEFORE)

    assert (
        ran.exit_code,
        f"{NEW_AREAS} must be a regular file" in ran.output,
        tree_drift(before, tree_snapshot(root)),
    ) == (1, True, ())


OWNED_AREAS = json.dumps({**json.loads(AREAS), "owner": "me"})


@pytest.mark.parametrize(
    "path, held, given",
    [
        pytest.param(OLD_AREAS, "{}\n", AREAS, id="an empty document"),
        pytest.param(OLD_AREAS, '{"areas": {}}\n', AREAS, id="empty areas"),
        pytest.param(NEW_AREAS, "{}\n", AREAS, id="an empty document at the new path"),
        pytest.param(
            OLD_AREAS, NO_AREAS_OWNED, OWNED_AREAS, id="empty areas and a field kept"
        ),
    ],
)
def test_an_install_replaces_a_hand_written_areas_file_that_holds_no_areas(
    tmp_path, path, held, given
):
    root = a.repo().with_file_text(path, held).build(tmp_path / "repo")

    ran = run_install(root, "--areas", given)

    assert (
        ran.exit_code,
        records_of(root),
        areas_in(root / NEW_AREAS),
    ) == (0, (NEW_AREAS, NEW_STAMP), json.loads(given))


def test_the_release_before_installs_beside_an_areas_file_at_the_new_path(tmp_path):
    root = (
        a.repo()
        .with_file_text(OLD_AREAS, HAND_WRITTEN)
        .with_file_text(NEW_AREAS, HAND_WRITTEN)
        .build(tmp_path / "repo")
    )

    ran = run_install(root, "--areas", AREAS, "--release", BEFORE)

    assert (ran.exit_code, records_of(root)) == (
        0,
        (OLD_AREAS, OLD_STAMP, NEW_AREAS),
    )


@pytest.mark.parametrize(
    "env, said",
    [
        pytest.param(
            lambda tmp: command_failing_on(tmp, "rm", f"*/{OLD_STAMP}", f"*/{NEW_STAMP}"),
            "could not remove {root}/" + NEW_STAMP + "; delete it yourself",
            id="the new stamp cannot be removed",
        ),
        pytest.param(
            lambda tmp: mv_failing_on_calls(
                tmp, (f"*/{NEW_STAMP}", 1), (f"*/{OLD_AREAS}", 1)
            ),
            "{root}/"
            + OLD_AREAS
            + " is still at {root}/"
            + NEW_AREAS
            + "; move it back yourself",
            id="the areas file cannot be moved back",
        ),
    ],
)
def test_a_record_that_cannot_be_restored_is_named_with_what_to_do(tmp_path, env, said):
    root = set_up_repo().build(tmp_path / "repo")

    ran = update(root, env=env(tmp_path))

    assert f"install: {said.format(root=root)}" in ran.output.splitlines()


def test_an_install_over_old_blocks_with_no_stamp_leaves_one_block_under_the_new_markers(
    tmp_path,
):
    root = (
        a.repo()
        .with_release_set_up(BEFORE, AREAS)
        .without_file(OLD_STAMP)
        .without_file("script/context")
        .without_file("script/decisions")
        .build(tmp_path / "repo")
    )

    ran = run_install(root, "--areas", AREAS)

    assert (
        ran.exit_code,
        tuple(block_count(text, "bjornstack") for text in marked_texts(root)),
        tuple(block_count(text, "workflow") for text in marked_texts(root)),
    ) == (0, ((1, 1), (1, 1)), ((0, 0), (0, 0)))


@pytest.mark.parametrize(
    "repo",
    [
        pytest.param(fresh_repo, id="a new project"),
        pytest.param(hand_written_repo, id="an areas file written by hand"),
    ],
)
def test_an_install_run_again_after_a_failed_stamp_write_succeeds(tmp_path, repo):
    root = repo().build(tmp_path / "repo")
    run_install(
        root,
        "--areas",
        AREAS,
        env=mv_failing_on_calls(tmp_path, (f"*/{NEW_STAMP}", 1)),
    )

    ran = run_install(root, "--areas", AREAS)

    assert (
        Installed(ran.exit_code, records_of(root), areas_in(root / NEW_AREAS))
        == installed()
    )
