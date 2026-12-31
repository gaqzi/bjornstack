"""The bulk read (`bd export`) carries a decision's notes under `notes`."""

import subprocess

from project_setup import a
from project_setup.contract.real_bd import bd, normalised, read_by_id
from project_setup.scripts import env_with_first_on_path

D1_AS_READ = {
    "_type": "issue",
    "id": "D1",
    "title": "New decision",
    "description": "n",
    "notes": "Decided in review.",
    "status": "open",
    "priority": 2,
    "issue_type": "decision",
    "owner": "OWNER",
    "created_at": "TIME",
    "created_by": "AUTHOR",
    "updated_at": "TIME",
    "labels": ["area:api"],
    "dependency_count": 0,
    "dependent_count": 0,
    "comment_count": 0,
}


def test_the_fake_bd_answers_a_decision_with_notes(fake_bin, tmp_path):
    d1 = (
        a.decision()
        .with_id("rb-d1")
        .with_title("New decision")
        .with_description("n")
        .with_notes("Decided in review.")
    )
    records = tmp_path / "records"
    records.write_text(a.jsonl(d1.build()), encoding="utf-8")

    done = subprocess.run(
        ["bd", "export"],
        env=env_with_first_on_path(fake_bin, BD_FAKE_RECORDS=str(records)),
        capture_output=True,
        text=True,
        check=False,
    )

    assert done.returncode == 0
    assert normalised(read_by_id(done.stdout, "rb-d1"), {"rb-d1": "D1"}) == D1_AS_READ


def test_a_real_bd_answers_a_decision_with_notes(real_bd_dir):
    d1 = bd(
        real_bd_dir,
        "create",
        "--type",
        "decision",
        "--silent",
        "New decision",
        "--labels",
        "area:api",
        "--description",
        "n",
        "--notes",
        "Decided in review.",
    ).splitlines()[-1]

    answer = bd(real_bd_dir, "export")

    assert normalised(read_by_id(answer, d1), {d1: "D1"}) == D1_AS_READ
