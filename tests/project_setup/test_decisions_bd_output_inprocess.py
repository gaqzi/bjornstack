"""Sociable tests of how script/decisions refuses what bd hands back, run in-process.

decisions.main runs in this process against the fake bd. The pure rules
beneath it (the title check, answer_text, failure_line) are pinned in
test_decisions_unit.py; the same refusals of script/context are in
test_context_main_inprocess.py. Each case ends in one stderr line and
nothing on stdout, as the interpreter would print and return it.
"""

import pytest

from project_setup.scripts import env_with_first_on_path, load_script

decisions = load_script("decisions")


def status_and_streams_of_main(repo, monkeypatch, capsys, fake_bin, tmp_path, env):
    for name, value in env_with_first_on_path(fake_bin, **env).items():
        monkeypatch.setenv(name, value)
    monkeypatch.setattr(decisions, "__file__", str(repo / "script" / "decisions"))
    monkeypatch.chdir(tmp_path)

    with pytest.raises(SystemExit) as exited:
        decisions.main()

    captured = capsys.readouterr()
    return (
        1 if isinstance(exited.value.code, str) else exited.value.code,
        captured.err + str(exited.value.code) + "\n",
        captured.out,
    )


def test_a_record_whose_title_is_the_number_7_is_refused_on_one_stderr_line_naming_the_title(
    repo, monkeypatch, capsys, fake_bin, tmp_path
):
    records = tmp_path / "records.jsonl"
    records.write_bytes(b'{"id": "rb-d1", "title": 7}\n')

    got = status_and_streams_of_main(
        repo,
        monkeypatch,
        capsys,
        fake_bin,
        tmp_path,
        {"BD_FAKE_RECORDS": str(records)},
    )

    assert got == (
        1,
        'script/decisions: bd did not return bead records: line 1: title is not a string: {"id": "rb-d1", "title": 7}\n',
        "",
    )
