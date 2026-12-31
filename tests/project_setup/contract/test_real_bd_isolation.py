"""Black-box integration of the real_bd_dir fixture: every case works on its own copy.

Two cases only, both cheap (no bd call): one per way the copy could be shared.
"""


def test_a_cases_database_is_not_the_template_directory(real_bd_dir, real_bd_template):
    assert real_bd_dir != real_bd_template


def test_a_file_written_in_a_cases_database_does_not_reach_the_template(
    real_bd_dir, real_bd_template
):
    (real_bd_dir / "written-by-the-case").write_text("only here")

    assert (real_bd_template / "written-by-the-case").exists() is False
