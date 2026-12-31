"""The bulk read (`bd export`) carries a task's parent and blockers, the epic's design and a blocker's close reason."""

import json
import subprocess

from project_setup import a
from project_setup.contract.real_bd import bd, normalised
from project_setup.scripts import env_with_first_on_path


def dependency(issue_id, depends_on_id, type):
    return {
        "issue_id": issue_id,
        "depends_on_id": depends_on_id,
        "type": type,
        "created_at": "TIME",
        "created_by": "AUTHOR",
        "metadata": "{}",
    }


E1_AS_READ = {
    "_type": "issue",
    "id": "E1",
    "title": "Order export",
    "design": "Orders are append-only.",
    "status": "open",
    "priority": 2,
    "issue_type": "epic",
    "owner": "OWNER",
    "created_at": "TIME",
    "created_by": "AUTHOR",
    "updated_at": "TIME",
    "dependency_count": 0,
    "dependent_count": 0,
    "comment_count": 0,
}
T1_AS_READ = {
    "_type": "issue",
    "id": "T1",
    "title": "Export one order",
    "status": "open",
    "priority": 2,
    "issue_type": "task",
    "owner": "OWNER",
    "created_at": "TIME",
    "created_by": "AUTHOR",
    "updated_at": "TIME",
    "labels": ["area:api"],
    "dependencies": [
        dependency("T1", "Y1", "blocks"),
        dependency("T1", "E1", "parent-child"),
    ],
    "dependency_count": 1,
    "dependent_count": 0,
    "comment_count": 0,
}
Y1_AS_READ = {
    "_type": "issue",
    "id": "Y1",
    "title": "Pick the export format",
    "status": "closed",
    "priority": 2,
    "issue_type": "task",
    "owner": "OWNER",
    "created_at": "TIME",
    "created_by": "AUTHOR",
    "updated_at": "TIME",
    "closed_at": "TIME",
    "close_reason": "JSON chosen",
    "dependency_count": 0,
    "dependent_count": 1,
    "comment_count": 0,
}


def read_all(answer, ids):
    """The records named by ids (real id -> stable name), in that order, normalised."""
    records = {
        r["id"]: r for r in map(json.loads, filter(str.strip, answer.splitlines()))
    }
    read = [normalised(records[id], ids) for id in ids]
    for record in read:
        if "dependencies" in record:
            # bd orders a bead's dependencies by its random ids, so compare them sorted
            record["dependencies"].sort(key=lambda d: (d["type"], d["depends_on_id"]))
    return read


def test_the_fake_bd_answers_a_task_under_an_epic_blocked_by_a_closed_bead(
    fake_bin, tmp_path
):
    epic = (
        a.bead()
        .epic()
        .with_id("rb-e1")
        .with_title("Order export")
        .with_labels()
        .with_description("")
        .with_design("Orders are append-only.")
    )
    task = (
        a.bead()
        .with_id("rb-t1")
        .with_description("")
        .with_parent("rb-e1")
        .blocked_by("rb-y1")
    )
    blocker = (
        a.bead()
        .with_id("rb-y1")
        .with_title("Pick the export format")
        .with_labels()
        .with_description("")
        .closed_as("JSON chosen")
        .with_dependent_count(1)
    )
    records = tmp_path / "records"
    records.write_text(
        a.jsonl(epic.build(), task.build(), blocker.build()), encoding="utf-8"
    )

    done = subprocess.run(
        ["bd", "export"],
        env=env_with_first_on_path(fake_bin, BD_FAKE_RECORDS=str(records)),
        capture_output=True,
        text=True,
        check=False,
    )

    assert done.returncode == 0
    assert read_all(done.stdout, {"rb-e1": "E1", "rb-t1": "T1", "rb-y1": "Y1"}) == [
        E1_AS_READ,
        T1_AS_READ,
        Y1_AS_READ,
    ]


def test_a_real_bd_answers_a_task_under_an_epic_blocked_by_a_closed_bead(real_bd_dir):
    epic = bd(
        real_bd_dir,
        "create",
        "--type",
        "epic",
        "--silent",
        "Order export",
        "--design",
        "Orders are append-only.",
    ).splitlines()[-1]
    task = bd(
        real_bd_dir,
        "create",
        "--type",
        "task",
        "--silent",
        "Export one order",
        "--labels",
        "area:api",
        "--parent",
        epic,
    ).splitlines()[-1]
    blocker = bd(
        real_bd_dir,
        "create",
        "--type",
        "task",
        "--silent",
        "Pick the export format",
    ).splitlines()[-1]
    bd(real_bd_dir, "close", blocker, "--reason", "JSON chosen")
    bd(real_bd_dir, "dep", "add", task, blocker)

    answer = bd(real_bd_dir, "export")

    assert read_all(answer, {epic: "E1", task: "T1", blocker: "Y1"}) == [
        E1_AS_READ,
        T1_AS_READ,
        Y1_AS_READ,
    ]
