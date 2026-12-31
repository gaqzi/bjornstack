"""The bulk read (`bd export`) writes U+0085 raw inside a JSON string; the fake does the same.

str.splitlines() breaks a line at U+0085, so a reader that splits the export
with it cuts a record in two. Both answers go through context.parse_bulk_read
and meet one literal: the answer holds the raw character, and the record's
title comes back whole.
"""

import subprocess

from project_setup import a
from project_setup.contract.real_bd import bd
from project_setup.scripts import env_with_first_on_path, load_script

context = load_script("context")

TITLE = "Define\x85schema"


def raw_and_read(answer):
    return "\x85" in answer, [
        record["title"] for record in context.parse_bulk_read(answer)
    ]


def test_the_fake_bd_answers_a_title_holding_a_next_line_character_raw(
    fake_bin, tmp_path
):
    records = tmp_path / "records"
    records.write_text(
        a.jsonl(a.bead().with_id("rb-t1").with_title(TITLE).build()), encoding="utf-8"
    )

    done = subprocess.run(
        ["bd", "export"],
        env=env_with_first_on_path(fake_bin, BD_FAKE_RECORDS=str(records)),
        capture_output=True,
        text=True,
        check=False,
    )

    assert raw_and_read(done.stdout) == (True, [TITLE])


def test_a_real_bd_answers_a_title_holding_a_next_line_character_raw(real_bd_dir):
    bd(real_bd_dir, "create", "--silent", TITLE)

    answer = bd(real_bd_dir, "export")

    assert raw_and_read(answer) == (True, [TITLE])
