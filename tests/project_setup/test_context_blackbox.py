"""Black-box tests of script/context, run as a subprocess against a fake bd.

The entry point `script/context --area <area>` is run as a subprocess; it
prints the decisions section for listed areas and refuses an unlisted one
with exit 2. `script/context <id>` prints the bead and the decisions of its
listed area labels, and refuses an id bd does not export with exit 1.
`script/context <id> --claim` claims the bead before printing it. Only
wiring gets a row here; rules are proved in unit tests of the script's pure functions
(test_context_unit.py), which is why this file is small. One decision
superseded by another proves the script reads `bd export`: the line it
prints comes only from the exported records.
"""

import json
import os
import shutil
import subprocess
from dataclasses import dataclass, replace

import pytest

from project_setup import a
from project_setup.scripts import env_with_first_on_path, script_path

pytestmark = pytest.mark.slow


@dataclass(frozen=True)
class Run:
    exit_code: int
    stdout: str
    stderr: str


def run(**overrides):
    return replace(
        Run(
            exit_code=0,
            stdout=(
                "━━ Decisions for: api\n"
                "\n"
                "Read a decision in full, with its rationale: bd show <id>\n"
            ),
            stderr="",
        ),
        **overrides,
    )


def run_script(repo, fake_bin, tmp_path, *args, answer="", first_export_fails=False):
    records = tmp_path / "answer"
    records.write_text(answer, encoding="utf-8")
    marker = (
        {"BD_FAKE_FIRST_EXPORT_FAILS": str(tmp_path / "first-export-failed")}
        if first_export_fails
        else {}
    )
    shutil.copy(script_path("context"), repo / "script" / "context")
    (repo / "script" / "context").chmod(0o755)
    done = subprocess.run(
        ["script/context", *args],
        cwd=repo,
        env=env_with_first_on_path(fake_bin, BD_FAKE_RECORDS=str(records), **marker),
        capture_output=True,
        text=True,
        check=False,
    )
    return Run(exit_code=done.returncode, stdout=done.stdout, stderr=done.stderr)


def test_an_area_with_no_decisions_prints_the_decisions_heading_and_how_to_read_one(
    repo, fake_bin, tmp_path
):
    got = run_script(repo, fake_bin, tmp_path, "--area", "api")

    assert got == run()


def test_a_decision_superseded_by_another_is_left_out_of_the_areas_decisions(
    repo, fake_bin, tmp_path
):
    d1 = (
        a.decision()
        .with_id("rb-d1")
        .with_title("Amounts are stored in cents")
        .accepted()
    )
    d2 = (
        a.decision()
        .with_id("rb-d2")
        .with_title("Amounts are stored as floats")
        .accepted()
        .superseded_by("rb-d1")
    )

    got = run_script(
        repo,
        fake_bin,
        tmp_path,
        "--area",
        "api",
        answer=a.jsonl(d1.build(), d2.build()),
    )

    assert got == run(
        stdout=(
            "━━ Decisions for: api\n"
            "\n"
            "rb-d1  Amounts are stored in cents\n"
            "\n"
            "Read a decision in full, with its rationale: bd show <id>\n"
        ),
    )


def test_an_area_the_areas_file_does_not_list_is_refused_and_no_decision_is_printed(
    repo, fake_bin, tmp_path
):
    d1 = (
        a.decision()
        .with_id("rb-d1")
        .with_title("Amounts are stored in cents")
        .accepted()
    )

    got = run_script(
        repo,
        fake_bin,
        tmp_path,
        "--area",
        "billing",
        answer=a.jsonl(d1.build()),
    )

    assert got == run(
        exit_code=2,
        stdout="",
        stderr="billing is not listed; valid areas: api, web\n",
    )


def test_a_bead_id_prints_the_bead_and_only_the_current_decisions_of_its_area(
    repo, fake_bin, tmp_path
):
    d1 = (
        a.decision()
        .with_id("rb-d1")
        .with_title("Amounts are stored in cents")
        .accepted()
    )
    d3 = (
        a.decision()
        .with_id("rb-d3")
        .with_title("Pages render on the server")
        .with_labels("area:web")
        .accepted()
    )

    got = run_script(
        repo,
        fake_bin,
        tmp_path,
        "rb-b1",
        answer=a.jsonl(d1.build(), d3.build(), a.bead().build()),
    )

    assert got == run(
        stdout=(
            "rb-b1 [OPEN] Export one order\n"
            "Labels: area:api\n"
            "\n"
            "DESCRIPTION\n"
            "  Write one order as JSON.\n"
            "\n"
            "━━ Dependencies\n"
            "\n"
            "(none)\n"
            "\n"
            "━━ Decisions for: api\n"
            "\n"
            "rb-d1  Amounts are stored in cents\n"
            "\n"
            "Read a decision in full, with its rationale: bd show <id>\n"
        ),
    )


def test_a_bead_id_that_bd_does_not_export_is_refused_with_exit_1_and_prints_nothing(
    repo, fake_bin, tmp_path
):
    got = run_script(
        repo,
        fake_bin,
        tmp_path,
        "rb-zzz",
        answer=a.jsonl(a.bead().build()),
    )

    assert got == run(exit_code=1, stdout="", stderr="script/context: no bead rb-zzz\n")


def test_a_bead_id_with_claim_claims_the_bead_before_printing_it_in_progress(
    repo, fake_bin, tmp_path
):
    got = run_script(
        repo,
        fake_bin,
        tmp_path,
        "rb-b1",
        "--claim",
        answer=a.jsonl(a.bead().build(), a.bead().with_id("rb-b2").build()),
    )

    statuses = [
        json.loads(line)["status"]
        for line in (tmp_path / "answer").read_text().splitlines()
    ]
    assert (statuses, got.stdout.splitlines()[0]) == (
        ["in_progress", "open"],
        "rb-b1 [IN_PROGRESS] Export one order",
    )


def test_an_area_prints_the_decisions_of_the_areas_it_loads_and_its_rules_files_without_frontmatter(
    repo, fake_bin, tmp_path
):
    (repo / ".beads" / "workflow-project-areas.json").write_text(
        a.areas().layered().text()
    )
    (repo / ".claude" / "rules").mkdir(parents=True)
    (repo / ".claude" / "rules" / "testing.md").write_text(
        "---\npaths: src/api/**\n---\nTests drive the public entry point.\n---\nKeep fixtures small."
    )
    (repo / ".claude" / "rules" / "style.md").write_text(
        "Name handlers after the verb.\n"
    )
    flags = (
        a.decision()
        .with_id("rb-d1")
        .with_title("Every change ships behind a flag")
        .with_labels("area:core")
        .accepted()
    )
    errors = (
        a.decision()
        .with_id("rb-d2")
        .with_title("Handlers return typed errors")
        .with_labels("area:api")
        .accepted()
    )

    got = run_script(
        repo,
        fake_bin,
        tmp_path,
        "--area",
        "api",
        answer=a.jsonl(flags.build(), errors.build()),
    )

    assert got == run(
        stdout=(
            "━━ Decisions for: api\n"
            "\n"
            "rb-d1  Every change ships behind a flag\n"
            "rb-d2  Handlers return typed errors\n"
            "\n"
            "Read a decision in full, with its rationale: bd show <id>\n"
            "\n"
            "━━ Rules: style\n"
            "\n"
            "  Name handlers after the verb.\n"
            "\n"
            "━━ Rules: testing\n"
            "\n"
            "  Tests drive the public entry point.\n"
            "  ---\n"
            "  Keep fixtures small.\n"
        ),
    )


def test_a_rules_file_hard_linked_to_a_file_outside_the_repo_is_refused_and_nothing_is_printed(
    repo, fake_bin, tmp_path
):
    (repo / ".beads" / "workflow-project-areas.json").write_text(
        a.areas().with_area("api", rules=["r"]).text()
    )
    (tmp_path / "elsewhere").mkdir()
    (tmp_path / "elsewhere" / "r.md").write_text("Outside text.\n")
    (repo / ".claude" / "rules").mkdir(parents=True)
    os.link(tmp_path / "elsewhere" / "r.md", repo / ".claude" / "rules" / "r.md")

    got = run_script(repo, fake_bin, tmp_path, "--area", "api")

    assert (got.exit_code, got.stdout, ".claude/rules/r.md" in got.stderr) == (
        2,
        "",
        True,
    )


def test_a_claimed_bead_whose_area_has_a_hard_linked_rules_file_is_refused_before_it_is_claimed(
    repo, fake_bin, tmp_path
):
    (repo / ".beads" / "workflow-project-areas.json").write_text(
        a.areas().with_area("api", rules=["r"]).text()
    )
    (tmp_path / "elsewhere").mkdir()
    (tmp_path / "elsewhere" / "r.md").write_text("Outside text.\n")
    (repo / ".claude" / "rules").mkdir(parents=True)
    os.link(tmp_path / "elsewhere" / "r.md", repo / ".claude" / "rules" / "r.md")

    got = run_script(
        repo,
        fake_bin,
        tmp_path,
        "rb-b1",
        "--claim",
        answer=a.jsonl(a.bead().build(), a.bead().with_id("rb-b2").build()),
    )

    statuses = [
        json.loads(line)["status"]
        for line in (tmp_path / "answer").read_text().splitlines()
    ]
    assert (
        got.exit_code,
        got.stdout,
        ".claude/rules/r.md" in got.stderr,
        statuses,
    ) == (
        2,
        "",
        True,
        ["open", "open"],
    )


def test_a_claim_is_refused_before_it_is_made_when_the_first_export_of_bd_fails(
    repo, fake_bin, tmp_path
):
    got = run_script(
        repo,
        fake_bin,
        tmp_path,
        "rb-b1",
        "--claim",
        answer=a.jsonl(a.bead().build()),
        first_export_fails=True,
    )

    statuses = [
        json.loads(line)["status"]
        for line in (tmp_path / "answer").read_text().splitlines()
    ]
    assert (got.exit_code, got.stdout, got.stderr, statuses) == (
        1,
        "",
        "script/context: bd export failed with exit code 1: bd: first export failed\n",
        ["open"],
    )
