import pytest

from project_setup.built_once import built_once


def test_a_second_request_for_a_directory_gets_the_first_build(tmp_path):
    built = []

    def build(directory):
        built.append(directory)
        (directory / "made").write_text("yes")

    first = built_once(tmp_path, "db", build)
    second = built_once(tmp_path, "db", build)

    assert (first, len(built), (second / "made").read_text()) == (second, 1, "yes")


def test_a_failed_build_is_not_handed_to_the_next_request(tmp_path):
    def broken(directory):
        (directory / "half").write_text("")
        raise RuntimeError("no database")

    with pytest.raises(RuntimeError):
        built_once(tmp_path, "db", broken)

    directory = built_once(tmp_path, "db", lambda d: (d / "whole").write_text(""))

    assert sorted(p.name for p in directory.iterdir()) == ["whole"]
