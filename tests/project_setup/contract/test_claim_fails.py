"""The fake bd fails only the claim when BD_FAKE_CLAIM_FAILS is set."""

import subprocess
from dataclasses import dataclass

from project_setup import a
from project_setup.scripts import env_with_first_on_path


@dataclass(frozen=True)
class Call:
    exit_code: int
    error_output: str
    records_changed: bool


def call_bd(fake_bin, tmp_path, *argv):
    records = tmp_path / "records"
    text = a.jsonl(a.bead().with_id("rb-b1").build())
    records.write_text(text, encoding="utf-8")
    done = subprocess.run(
        ["bd", *argv],
        env=env_with_first_on_path(
            fake_bin,
            BD_FAKE_RECORDS=str(records),
            BD_FAKE_CLAIM_FAILS="already claimed by alice",
        ),
        capture_output=True,
        text=True,
        check=False,
    )
    return Call(done.returncode, done.stderr, records.read_text() != text)


def test_the_fake_bd_fails_a_claim_with_the_given_text_and_leaves_the_bead_open(
    fake_bin, tmp_path
):
    got = call_bd(fake_bin, tmp_path, "update", "--claim", "--", "rb-b1")

    assert got == Call(1, "already claimed by alice\n", False)


def test_the_fake_bd_still_answers_an_export_when_only_the_claim_fails(
    fake_bin, tmp_path
):
    got = call_bd(fake_bin, tmp_path, "export")

    assert got == Call(0, "", False)
