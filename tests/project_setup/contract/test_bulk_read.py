"""The bulk read (`bd export`) answers the same record from the fake and from real bd."""

import subprocess

from project_setup import a
from project_setup.contract.real_bd import bd, normalised, read_by_id
from project_setup.scripts import env_with_first_on_path

D2_AS_READ = {
    "_type": "issue",
    "id": "D2",
    "title": "Old decision",
    "description": "o",
    "status": "closed",
    "priority": 2,
    "issue_type": "decision",
    "owner": "OWNER",
    "created_at": "TIME",
    "created_by": "AUTHOR",
    "updated_at": "TIME",
    "closed_at": "TIME",
    "close_reason": "accepted",
    "labels": ["area:api"],
    "dependencies": [
        {
            "issue_id": "D2",
            "depends_on_id": "D1",
            "type": "supersedes",
            "created_at": "TIME",
            "created_by": "AUTHOR",
            "metadata": "{}",
        }
    ],
    "dependency_count": 0,
    "dependent_count": 0,
    "comment_count": 0,
}


def test_the_fake_bd_answers_decision_d2_closed_accepted_and_superseded_by_d1(
    fake_bin, tmp_path
):
    d1 = a.decision().with_id("rb-d1").with_title("New decision")
    d2 = (
        a.decision()
        .with_id("rb-d2")
        .with_title("Old decision")
        .with_description("o")
        .accepted()
        .superseded_by("rb-d1")
    )
    records = tmp_path / "records"
    records.write_text(a.jsonl(d1.build(), d2.build()), encoding="utf-8")

    done = subprocess.run(
        ["bd", "export"],
        env=env_with_first_on_path(fake_bin, BD_FAKE_RECORDS=str(records)),
        capture_output=True,
        text=True,
        check=False,
    )

    assert done.returncode == 0
    assert (
        normalised(read_by_id(done.stdout, "rb-d2"), {"rb-d1": "D1", "rb-d2": "D2"})
        == D2_AS_READ
    )


def test_a_real_bd_answers_decision_d2_closed_accepted_and_superseded_by_d1(
    real_bd_dir,
):
    create = ["create", "--type", "decision", "--silent"]
    d1 = bd(
        real_bd_dir,
        *create,
        "New decision",
        "--labels",
        "area:api",
        "--description",
        "n",
    ).splitlines()[-1]
    d2 = bd(
        real_bd_dir,
        *create,
        "Old decision",
        "--labels",
        "area:api",
        "--description",
        "o",
    ).splitlines()[-1]
    bd(real_bd_dir, "close", d2, "--reason", "accepted")
    bd(real_bd_dir, "supersede", d2, "--with", d1)

    answer = bd(real_bd_dir, "export")

    assert normalised(read_by_id(answer, d2), {d1: "D1", d2: "D2"}) == D2_AS_READ
