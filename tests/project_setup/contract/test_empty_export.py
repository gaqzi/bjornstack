"""The bulk read (`bd export`) of a database with no beads is the empty answer, from the fake and from real bd."""

import subprocess

from project_setup.scripts import env_with_first_on_path

EMPTY_ANSWER = ""


def test_the_fake_bd_answers_an_empty_database_with_the_empty_answer(fake_bin):
    done = subprocess.run(
        ["bd", "export"],
        env=env_with_first_on_path(fake_bin),
        capture_output=True,
        text=True,
        check=False,
    )

    assert (done.returncode, done.stdout) == (0, EMPTY_ANSWER)


def test_a_real_bd_answers_an_empty_database_with_the_empty_answer(
    real_bd_empty_export,
):
    assert real_bd_empty_export == EMPTY_ANSWER
