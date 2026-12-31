"""The fake bd refuses any call the contract suite does not cover."""

import subprocess
from dataclasses import dataclass

import pytest

from project_setup import a
from project_setup.scripts import env_with_first_on_path


@dataclass(frozen=True)
class Refusal:
    exit_code: int
    error_output: str


def test_the_fake_bd_exits_97_and_names_a_call_no_contract_case_covers(fake_bin):
    done = subprocess.run(
        ["bd", "list", "--json"],
        env=env_with_first_on_path(fake_bin),
        capture_output=True,
        text=True,
        check=False,
    )

    assert Refusal(done.returncode, done.stderr) == Refusal(
        97, "fake bd: call not covered by the contract: list --json\n"
    )


@pytest.mark.parametrize(
    "argv, call_named",
    [
        (["update", "--claim", "rb-b1"], "update --claim rb-b1"),
        (["update", "--claim", "--", "rb-zzz"], "update --claim -- rb-zzz"),
    ],
    ids=["claim without the -- separator", "claim of an id the records file lacks"],
)
def test_the_fake_bd_refuses_a_claim_it_does_not_cover_and_names_the_call(
    fake_bin, tmp_path, argv, call_named
):
    records = tmp_path / "records"
    records.write_text(a.jsonl(a.bead().with_id("rb-b1").build()), encoding="utf-8")

    done = subprocess.run(
        ["bd", *argv],
        env=env_with_first_on_path(fake_bin, BD_FAKE_RECORDS=str(records)),
        capture_output=True,
        text=True,
        check=False,
    )

    assert Refusal(done.returncode, done.stderr) == Refusal(
        97, "fake bd: call not covered by the contract: " + call_named + "\n"
    )
