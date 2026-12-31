"""Solitary unit tests of how an area's context takes in the areas it loads.

Literal areas data in, literal names out. with_loaded is the rule for whose
decisions a context lists: the named areas plus the listed, well-formed areas
they load, one level deep. field_names reads a field (loads or rules) of the
named areas as clean names. The wiring is proved in test_context_blackbox.py
and test_context_main_inprocess.py.
"""

import pytest

from project_setup import a
from project_setup.scripts import load_script

context = load_script("context")


def test_an_area_that_loads_nothing_is_the_only_area_in_its_context():
    areas = a.areas().with_area("core").build()

    assert context.with_loaded(areas, ["core"]) == ["core"]


@pytest.mark.parametrize(
    "areas, named, want",
    [
        pytest.param(
            a.areas().layered(),
            ["api"],
            ["api", "core"],
            id="an_area_adds_the_areas_it_loads",
        ),
        pytest.param(
            a.areas().layered(),
            ["top"],
            ["api", "top"],
            id="a_loaded_area_does_not_bring_in_what_it_loads_itself",
        ),
        pytest.param(
            a.areas().layered(),
            ["web", "api"],
            ["api", "core", "web"],
            id="several_areas_give_each_area_once_in_name_order",
        ),
        pytest.param(
            a.areas()
            .with_area("core")
            .with_area("web", loads=["core", "ghost", "Bad Name"]),
            ["web"],
            ["core", "web"],
            id="a_load_that_names_no_listed_area_is_dropped",
        ),
        pytest.param(
            a.areas()
            .with_area("core")
            .with_area("core\nevil")
            .with_area("web", loads=["core", "evil"]),
            ["web"],
            ["core", "web"],
            id="a_load_equal_to_half_of_a_multi_line_key_loads_nothing",
        ),
        pytest.param(
            a.areas()
            .with_area("core")
            .with_area("web", loads=[7, None, ["core"], "core"]),
            ["web"],
            ["core", "web"],
            id="a_load_that_is_not_a_string_is_dropped",
        ),
        pytest.param(
            a.areas().with_area("web", loads="core"),
            ["web"],
            ["web"],
            id="loads_that_is_not_a_list_loads_nothing",
        ),
    ],
)
def test_the_areas_of_a_context_are_the_named_areas_and_the_listed_areas_they_load(
    areas, named, want
):
    assert context.with_loaded(areas.build(), named) == want


@pytest.mark.parametrize(
    "areas, named, field, want",
    [
        pytest.param(
            a.areas()
            .with_area("api", rules=["testing", "style"])
            .with_area("web", rules=["style", "pages"]),
            ["api", "web"],
            "rules",
            ["pages", "style", "testing"],
            id="names_across_areas_come_once_in_name_order",
        ),
        pytest.param(
            a.areas().with_area(
                "web",
                rules=[
                    "../outside",
                    "has space",
                    "new\nline",
                    "testing\n",
                    "Upper",
                    "",
                ],
            ),
            ["web"],
            "rules",
            [],
            id="a_name_that_is_not_well_formed_is_dropped",
        ),
        pytest.param(
            a.areas().with_area("web", rules=[7, None, ["style"], "style"]),
            ["web"],
            "rules",
            ["style"],
            id="an_entry_that_is_not_a_string_is_dropped",
        ),
        pytest.param(
            a.areas().with_area("web", rules="style"),
            ["web"],
            "rules",
            [],
            id="a_field_that_is_not_a_list_gives_nothing",
        ),
        pytest.param(
            a.areas().with_area("api", rules=["style"]),
            ["api", "ghost"],
            "rules",
            ["style"],
            id="a_named_area_the_file_does_not_list_gives_nothing",
        ),
        pytest.param(
            a.areas().with_area("web", loads=["core", "ghost"], rules=["style"]),
            ["web"],
            "loads",
            ["core", "ghost"],
            id="the_field_is_the_one_asked_for",
        ),
    ],
)
def test_the_names_a_field_gives_for_named_areas_are_the_well_formed_ones_once_in_name_order(
    areas, named, field, want
):
    assert context.field_names(areas.build(), named, field) == want
