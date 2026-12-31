"""Solitary unit tests of the pure functions in the project-setup beads-plan script.

candidates, taken_prefixes, config_values, check_prefix and plan take plain
values and return plain values; nothing is read or mocked.
The state under test of plan() is its arguments (spread into the call) and
its result dict. Each write entry has its own factory, one per key.
Messages are only pinned by the fragment the story names, so a test that
compares a whole result swaps the message for that fragment first
(`error_as`), which keeps the comparison to one value.
"""

import pytest

from project_setup.scripts import load_skill_script

beads_plan = load_skill_script("beads-plan")


TAKEN = {"wf", "bs"}


def plan_inputs(**overrides):
    clean = {
        "name": "shop",
        "config_text": None,
        "prefix": "sh",
        "taken": TAKEN,
    }
    return {**clean, **overrides}


def issue_prefix_write(**overrides):
    clean = {"key": "issue-prefix", "wanted": "sh", "current": None, "status": "add"}
    return {**clean, **overrides}


def shared_server_write(**overrides):
    clean = {
        "key": "dolt.shared-server",
        "wanted": "true",
        "current": None,
        "status": "add",
    }
    return {**clean, **overrides}


def auto_commit_write(**overrides):
    clean = {
        "key": "dolt.auto-commit",
        "wanted": "on",
        "current": None,
        "status": "add",
    }
    return {**clean, **overrides}


def planned(**overrides):
    clean = {
        "name": "shop",
        "candidates": ["sh", "so", "sp"],
        "init": True,
        "error": None,
        "writes": [issue_prefix_write(), shared_server_write(), auto_commit_write()],
    }
    return {**clean, **overrides}


def error_as(result, fragment):
    """The result with its error replaced by `fragment` when the error contains it."""
    error = result["error"] or ""
    return {**result, "error": fragment if fragment in error else error}


def test_a_fresh_repo_with_a_free_prefix_is_initialised_with_all_three_keys_added():
    assert beads_plan.plan(**plan_inputs()) == planned()


def config_text(**overrides):
    clean = {"prefix": "wf", "shared": "  shared-server: true\n", "commit": ""}
    c = {**clean, **overrides}
    return f"issue-prefix: {c['prefix']}\ndolt:\n{c['shared']}{c['commit']}"


@pytest.mark.parametrize(
    "name, taken, want",
    [
        pytest.param(
            "shop",
            TAKEN,
            ["sh", "so", "sp"],
            id="a one-word name gives its first two letters, then the first letter with each later one",
        ),
        pytest.param(
            "skills--parts",
            TAKEN,
            ["sp", "sk", "si", "sl", "ss"],
            id="a two-word name leads with its initials",
        ),
        pytest.param(
            "big-shop",
            TAKEN,
            ["bi", "bg", "bh", "bo", "bp"],
            id="initials that are taken are skipped",
        ),
        pytest.param(
            "my-big-shop",
            TAKEN,
            ["mbs", "mb", "my", "mi", "mg"],
            id="three words give three initials first",
        ),
        pytest.param(
            "a1b",
            TAKEN,
            ["ab"],
            id="a digit separates words and is dropped, duplicates are dropped",
        ),
        pytest.param(
            "shop", {"sh"}, ["so", "sp"], id="a taken first choice is left out"
        ),
        pytest.param("a", TAKEN, [], id="one letter gives nothing"),
        pytest.param("9-", TAKEN, [], id="no letters gives nothing"),
    ],
)
def test_candidates_come_in_order_without_taken_or_duplicates(name, taken, want):
    assert beads_plan.candidates(name, taken) == want


def test_candidates_stop_at_the_limit():
    assert beads_plan.candidates("skills--parts", set(), limit=2) == ["sp", "sk"]


@pytest.mark.parametrize(
    "entries, want",
    [
        pytest.param(
            ["wf", "bs"], {"wf", "bs"}, id="database directories are prefixes"
        ),
        pytest.param(
            ["wf", "bd_3d", "beads_global"],
            {"wf"},
            id="the server's own databases are dropped",
        ),
        pytest.param([".git", "wf"], {"wf"}, id="hidden entries are dropped"),
        pytest.param([], set(), id="no entries gives no prefixes"),
    ],
)
def test_taken_prefixes_are_the_entry_names_without_server_internals(entries, want):
    assert beads_plan.taken_prefixes(entries) == want


@pytest.mark.parametrize(
    "text, want",
    [
        pytest.param(
            'issue-prefix: wf\ndolt:\n  shared-server: true\n  auto-commit: "on"\n',
            {
                "issue-prefix": "wf",
                "dolt.shared-server": "true",
                "dolt.auto-commit": "on",
            },
            id="nested form",
        ),
        pytest.param(
            'issue-prefix: "wf"\ndolt.shared-server: true\ndolt.auto-commit: "on"\n',
            {
                "issue-prefix": "wf",
                "dolt.shared-server": "true",
                "dolt.auto-commit": "on",
            },
            id="flat dotted form with quotes stripped",
        ),
        pytest.param(
            "# issue-prefix: zz\nissue-prefix: wf\n",
            {"issue-prefix": "wf"},
            id="commented lines are ignored",
        ),
        pytest.param(
            "issue-prefix: wf\nexport.auto: false\nsync:\n  mode: git\n",
            {"issue-prefix": "wf"},
            id="other keys and blocks are ignored",
        ),
        pytest.param("", {}, id="empty text has no values"),
    ],
)
def test_config_values_reads_the_three_keys_in_either_form(text, want):
    assert beads_plan.config_values(text) == want


@pytest.mark.parametrize(
    "prefix, fragment",
    [
        pytest.param(
            "wf",
            '"wf" is already used on the shared dolt server',
            id="a taken prefix is refused",
        ),
        pytest.param("w", "is not a valid prefix", id="one letter is invalid"),
        pytest.param("1a", "is not a valid prefix", id="a leading digit is invalid"),
        pytest.param("WF", "is not a valid prefix", id="upper case is invalid"),
        pytest.param("a_b", "is not a valid prefix", id="an underscore is invalid"),
    ],
)
def test_check_prefix_names_why_a_prefix_is_refused(prefix, fragment):
    assert fragment in beads_plan.check_prefix(prefix, TAKEN)


@pytest.mark.parametrize("prefix", ["sh", "my-shop2"])
def test_check_prefix_accepts_a_free_valid_prefix(prefix):
    assert beads_plan.check_prefix(prefix, TAKEN) is None


def test_a_partial_setup_keeps_its_keys_and_adds_the_missing_one():
    result = beads_plan.plan(**plan_inputs(config_text=config_text(), prefix=None))

    assert result == planned(
        candidates=[],
        init=False,
        writes=[
            issue_prefix_write(wanted="wf", current="wf", status="keep"),
            shared_server_write(current="true", status="keep"),
            auto_commit_write(),
        ],
    )


def test_a_differing_value_is_shown_and_never_overwritten():
    commit = "  auto-commit: batch\n"

    result = beads_plan.plan(
        **plan_inputs(config_text=config_text(commit=commit), prefix=None)
    )

    assert result == planned(
        candidates=[],
        init=False,
        writes=[
            issue_prefix_write(wanted="wf", current="wf", status="keep"),
            shared_server_write(current="true", status="keep"),
            auto_commit_write(current="batch", status="differs"),
        ],
    )


def test_the_configs_own_prefix_is_not_checked_against_taken_when_given_again():
    result = beads_plan.plan(**plan_inputs(config_text=config_text(), prefix="wf"))

    assert result == planned(
        candidates=[],
        init=False,
        writes=[
            issue_prefix_write(wanted="wf", current="wf", status="keep"),
            shared_server_write(current="true", status="keep"),
            auto_commit_write(),
        ],
    )


def test_an_existing_config_without_a_prefix_takes_the_chosen_one_without_init():
    result = beads_plan.plan(
        **plan_inputs(config_text="dolt:\n  shared-server: true\n")
    )

    assert result == planned(
        init=False,
        writes=[
            issue_prefix_write(),
            shared_server_write(current="true", status="keep"),
            auto_commit_write(),
        ],
    )


@pytest.mark.parametrize(
    "arguments, candidates, fragment",
    [
        pytest.param(
            plan_inputs(prefix=None),
            ["sh", "so", "sp"],
            "prefix is needed",
            id="a fresh repo with no chosen prefix needs one",
        ),
        pytest.param(
            plan_inputs(config_text="dolt:\n  shared-server: true\n", prefix=None),
            ["sh", "so", "sp"],
            "prefix is needed",
            id="a config without a prefix and none chosen needs one",
        ),
        pytest.param(
            plan_inputs(prefix="wf"),
            ["sh", "so", "sp"],
            '"wf" is already used on the shared dolt server',
            id="a taken prefix is refused",
        ),
        pytest.param(
            plan_inputs(prefix="1x"),
            ["sh", "so", "sp"],
            "is not a valid prefix",
            id="an invalid prefix is refused",
        ),
        pytest.param(
            plan_inputs(config_text=config_text(), prefix="xx"),
            [],
            'config already has issue-prefix "wf"',
            id="a prefix that disagrees with the config is refused",
        ),
    ],
)
def test_a_plan_that_cannot_proceed_carries_an_error_and_no_writes(
    arguments, candidates, fragment
):
    result = beads_plan.plan(**arguments)

    assert error_as(result, fragment) == planned(
        init=False,
        error=fragment,
        writes=[],
        candidates=candidates,
    )


NORMAL_CONFIG = 'issue-prefix: wf\ndolt:\n  shared-server: true\n  auto-commit: "on"\n'


@pytest.mark.parametrize(
    "text, want",
    [
        pytest.param(NORMAL_CONFIG, [], id="the normal nested config is readable"),
        pytest.param(
            'dolt.auto-commit: "on"\n', [], id="the flat dotted form is readable"
        ),
        pytest.param(
            "# dolt: {auto-commit: batch}\n# issue-prefix: [wf]\nissue-prefix: wf\n",
            [],
            id="a key name only in a comment is not looked at",
        ),
        pytest.param(
            "issue-prefix: wf\ndolt: {auto-commit: batch}\n",
            ["dolt"],
            id="a flow mapping under dolt is unreadable",
        ),
        pytest.param(
            "dolt:\n    auto-commit: batch\n    auto-commit: on\n",
            ["dolt.auto-commit"],
            id="a key given twice is ambiguous",
        ),
        pytest.param(
            "issue-prefix: wf\nissue-prefix: xx\n",
            ["issue-prefix"],
            id="a top-level key given twice is ambiguous",
        ),
        pytest.param(
            "issue-prefix: [wf]\n",
            ["issue-prefix"],
            id="a flow sequence value is unreadable",
        ),
    ],
)
def test_unreadable_keys_names_the_wanted_keys_config_values_cannot_read(text, want):
    assert beads_plan.unreadable_keys(text) == want


def test_a_config_with_an_unreadable_key_is_refused_before_anything_is_planned():
    text = "issue-prefix: wf\ndolt: {auto-commit: batch}\n"

    result = beads_plan.plan(**plan_inputs(config_text=text, prefix=None))

    assert error_as(result, "cannot read .beads/config.yaml") == planned(
        init=False,
        error="cannot read .beads/config.yaml",
        writes=[],
        candidates=[],
    )


def test_the_refusal_of_an_unreadable_config_names_the_key():
    text = "issue-prefix: wf\ndolt: {auto-commit: batch}\n"

    result = beads_plan.plan(**plan_inputs(config_text=text, prefix=None))

    assert error_as(result, "dolt") == planned(
        init=False, error="dolt", writes=[], candidates=[]
    )


def bd_initialised_planned(**overrides):
    """The plan for a repo whose prefix only bd's metadata.json holds."""
    clean = {
        "candidates": [],
        "init": False,
        "writes": [
            issue_prefix_write(),
            shared_server_write(),
            auto_commit_write(),
        ],
    }
    return planned(**{**clean, **overrides})


COMMENT_ONLY_CONFIG = '# issue-prefix: ""\n# dolt:\n#   shared-server: false\n'


@pytest.mark.parametrize(
    "arguments, want",
    [
        pytest.param(
            plan_inputs(config_text=COMMENT_ONLY_CONFIG, prefix=None, database="sh"),
            bd_initialised_planned(),
            id="a bd-initialised repo with no chosen prefix keeps the database as its prefix",
        ),
        pytest.param(
            plan_inputs(config_text=COMMENT_ONLY_CONFIG, prefix="sh", database="sh"),
            bd_initialised_planned(),
            id="the same prefix given again is fine",
        ),
        pytest.param(
            plan_inputs(
                config_text=COMMENT_ONLY_CONFIG,
                prefix=None,
                database="sh",
                taken={"sh", "wf"},
            ),
            bd_initialised_planned(),
            id="the database prefix is not checked against taken",
        ),
        pytest.param(
            plan_inputs(config_text=None, prefix=None, database="sh"),
            bd_initialised_planned(),
            id="metadata without any config still needs no init",
        ),
        pytest.param(
            plan_inputs(config_text=None, prefix=None, database="h"),
            bd_initialised_planned(
                writes=[
                    issue_prefix_write(wanted="h"),
                    shared_server_write(),
                    auto_commit_write(),
                ]
            ),
            id="a one-letter database is kept as the prefix without being checked against taken",
        ),
        pytest.param(
            plan_inputs(
                config_text="dolt:\n  shared-server: true\n",
                prefix=None,
                database="sh",
            ),
            bd_initialised_planned(
                writes=[
                    issue_prefix_write(),
                    shared_server_write(current="true", status="keep"),
                    auto_commit_write(),
                ]
            ),
            id="the dolt keys keep their own status",
        ),
        pytest.param(
            plan_inputs(config_text=config_text(), prefix=None, database="sh"),
            planned(
                candidates=[],
                init=False,
                writes=[
                    issue_prefix_write(wanted="wf", current="wf", status="keep"),
                    shared_server_write(current="true", status="keep"),
                    auto_commit_write(),
                ],
            ),
            id="a prefix in the config wins over the database",
        ),
    ],
)
def test_a_repo_whose_prefix_is_only_in_bd_metadata_is_planned_without_init_or_candidates(
    arguments, want
):
    assert beads_plan.plan(**arguments) == want


def test_a_prefix_that_differs_from_the_databases_is_refused():
    result = beads_plan.plan(
        **plan_inputs(config_text=COMMENT_ONLY_CONFIG, prefix="so", database="sh")
    )

    assert error_as(result, 'already initialised with prefix "sh"') == planned(
        candidates=[],
        init=False,
        error='already initialised with prefix "sh"',
        writes=[],
    )


@pytest.mark.parametrize(
    "text, want",
    [
        pytest.param(None, None, id="no metadata.json gives no database"),
        pytest.param('{"dolt_database": "sh"}', "sh", id="the dolt_database string"),
        pytest.param('{"dolt_database": "h"}', "h", id="a one-letter database"),
        pytest.param(
            '{"backend": "dolt", "dolt_database": "my-shop2"}',
            "my-shop2",
            id="other keys are ignored",
        ),
    ],
)
def test_database_of_reads_the_dolt_database_from_metadata(text, want):
    assert beads_plan.database_of(text) == want


@pytest.mark.parametrize(
    "text",
    [
        pytest.param("{not json", id="invalid json"),
        pytest.param("", id="empty text"),
        pytest.param('["sh"]', id="a list"),
        pytest.param('"sh"', id="a string"),
        pytest.param("{}", id="a missing dolt_database"),
        pytest.param('{"dolt_database": 5}', id="a non-string dolt_database"),
        pytest.param('{"dolt_database": null}', id="a null dolt_database"),
        pytest.param('{"dolt_database": "SH"}', id="upper case"),
        pytest.param('{"dolt_database": "1x"}', id="a leading digit"),
        pytest.param('{"dolt_database": "a_b"}', id="an underscore"),
        pytest.param('{"dolt_database": ""}', id="an empty string"),
    ],
)
def test_database_of_refuses_metadata_it_cannot_read(text):
    with pytest.raises(ValueError, match="cannot read .beads/metadata.json"):
        beads_plan.database_of(text)
