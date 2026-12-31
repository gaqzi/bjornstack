"""A claimed bead reads back in_progress with its claimant and lease, from the fake and from real bd."""

import subprocess

import pytest

from project_setup import a
from project_setup.contract.real_bd import bd, normalised, read_by_id
from project_setup.scripts import env_with_first_on_path

B1_AS_CLAIMED = {
    "_type": "issue",
    "id": "B1",
    "title": "Export one order",
    "description": "Write one order as JSON.",
    "status": "in_progress",
    "priority": 2,
    "issue_type": "task",
    "assignee": "AUTHOR",
    "owner": "OWNER",
    "created_at": "TIME",
    "created_by": "AUTHOR",
    "updated_at": "TIME",
    "started_at": "TIME",
    "lease_expires_at": "TIME",
    "heartbeat_at": "TIME",
    "labels": ["area:api"],
    "dependency_count": 0,
    "dependent_count": 0,
    "comment_count": 0,
}


@pytest.mark.slow
def test_the_fake_bd_reads_a_claimed_bead_in_progress_with_its_claimant_and_lease(
    fake_bin, tmp_path
):
    records = tmp_path / "records"
    records.write_text(
        a.jsonl(a.bead().with_id("rb-b1").build(), a.bead().with_id("rb-b2").build()),
        encoding="utf-8",
    )
    env = env_with_first_on_path(fake_bin, BD_FAKE_RECORDS=str(records))

    claim = subprocess.run(
        ["bd", "update", "--claim", "--", "rb-b1"],
        env=env,
        capture_output=True,
        text=True,
        check=False,
    )
    done = subprocess.run(
        ["bd", "export"], env=env, capture_output=True, text=True, check=False
    )

    assert claim.returncode == 0
    assert (
        normalised(read_by_id(done.stdout, "rb-b1"), {"rb-b1": "B1"}),
        read_by_id(done.stdout, "rb-b2")["status"],
    ) == (B1_AS_CLAIMED, "open")


def test_a_real_bd_reads_a_claimed_bead_in_progress_with_its_claimant_and_lease(
    real_bd_dir,
):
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
    ).splitlines()[-1]
    bd(real_bd_dir, "update", "--claim", "--", b1)

    answer = bd(real_bd_dir, "export")

    assert normalised(read_by_id(answer, b1), {b1: "B1"}) == B1_AS_CLAIMED
