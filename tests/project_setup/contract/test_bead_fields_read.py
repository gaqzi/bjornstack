"""The bulk read (`bd export`) carries a task's description, design, acceptance criteria and notes."""

import subprocess

import pytest

from project_setup import a
from project_setup.contract.real_bd import bd, normalised, read_by_id
from project_setup.scripts import env_with_first_on_path

B1_AS_READ = {
    "_type": "issue",
    "id": "B1",
    "title": "Export one order",
    "description": "Write one order as JSON.",
    "design": "Stream the rows.",
    "acceptance_criteria": "One order per line.",
    "notes": "Agreed in review.",
    "status": "open",
    "priority": 2,
    "issue_type": "task",
    "owner": "OWNER",
    "created_at": "TIME",
    "created_by": "AUTHOR",
    "updated_at": "TIME",
    "labels": ["area:api"],
    "dependency_count": 0,
    "dependent_count": 0,
    "comment_count": 0,
}


@pytest.mark.slow
def test_the_fake_bd_answers_a_task_with_design_acceptance_and_notes(
    fake_bin, tmp_path
):
    b1 = (
        a.bead()
        .with_id("rb-b1")
        .with_design("Stream the rows.")
        .with_acceptance_criteria("One order per line.")
        .with_notes("Agreed in review.")
    )
    records = tmp_path / "records"
    records.write_text(a.jsonl(b1.build()), encoding="utf-8")

    done = subprocess.run(
        ["bd", "export"],
        env=env_with_first_on_path(fake_bin, BD_FAKE_RECORDS=str(records)),
        capture_output=True,
        text=True,
        check=False,
    )

    assert done.returncode == 0
    assert normalised(read_by_id(done.stdout, "rb-b1"), {"rb-b1": "B1"}) == B1_AS_READ


def test_a_real_bd_answers_a_task_with_design_acceptance_and_notes(real_bd_dir):
    b1 = bd(
        real_bd_dir,
        "create",
        "--type",
        "task",
        "--silent",
        "Export one order",
        "--labels",
        "area:api",
        "--description",
        "Write one order as JSON.",
        "--design",
        "Stream the rows.",
        "--acceptance",
        "One order per line.",
        "--notes",
        "Agreed in review.",
    ).splitlines()[-1]

    answer = bd(real_bd_dir, "export")

    assert normalised(read_by_id(answer, b1), {b1: "B1"}) == B1_AS_READ
