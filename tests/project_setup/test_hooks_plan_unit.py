"""Solitary unit tests of the pure functions in the project-setup hooks-plan script.

git_hooks_path, hook_files, session_hook and plan take plain values and return
plain values; nothing is read or mocked.
The state under test of plan() is its arguments (spread into the call) and its
result dict. Each nested group of the result has its own factory.
Messages are only pinned by the fragment the story names (`error_as`), so a
test that compares a whole result swaps the message for that fragment first.
"""

import json

import pytest

from project_setup.scripts import load_skill_script

hooks_plan = load_skill_script("hooks-plan")

PRIME = "bd prime --hook-json"


def settings_text(data):
    return json.dumps(data, indent=2) + "\n"


def prime_entry(**overrides):
    clean = {"matcher": "", "hooks": [{"type": "command", "command": PRIME}]}
    return {**clean, **overrides}


def only_session_hook_file():
    return settings_text({"hooks": {"SessionStart": [prime_entry()]}})


def plan_inputs(**overrides):
    clean = {
        "hooks_path_now": None,
        "hooks_dir_names": [],
        "settings_text": only_session_hook_file(),
    }
    return {**clean, **overrides}


def core_hooks_path(**overrides):
    clean = {"wanted": ".beads/hooks", "now": None, "status": "add"}
    return {**clean, **overrides}


def session_hook(**overrides):
    clean = {
        "file": ".claude/settings.json",
        "command": PRIME,
        "status": "keep",
        "settings_after": None,
    }
    return {**clean, **overrides}


def planned(**overrides):
    clean = {
        "error": None,
        "core_hooks_path": core_hooks_path(),
        "git_hooks_files": [],
        "session_hook": session_hook(),
    }
    return {**clean, **overrides}


def error_as(result, fragment):
    """The result with its error replaced by `fragment` when the error contains it."""
    error = result["error"] or ""
    return {**result, "error": fragment if fragment in error else error}


def test_a_repo_with_no_hooks_path_and_the_session_hook_in_place_plans_only_the_hooks_path():
    assert hooks_plan.plan(**plan_inputs()) == planned()


@pytest.mark.parametrize(
    "current, want",
    [
        pytest.param(None, core_hooks_path(), id="unset is added"),
        pytest.param(
            ".beads/hooks",
            core_hooks_path(now=".beads/hooks", status="keep"),
            id="already beads hooks is kept",
        ),
        pytest.param(
            ".husky",
            core_hooks_path(now=".husky", status="replaces"),
            id="another hooks dir is replaced and reported as it is now",
        ),
    ],
)
def test_git_hooks_path_reports_the_status_of_the_current_value(current, want):
    assert hooks_plan.git_hooks_path(current) == want


def test_hook_files_drops_samples_and_sorts_the_rest():
    names = ["pre-commit", "commit-msg.sample", "applypatch-msg", "pre-commit.sample"]

    assert hooks_plan.hook_files(names) == ["applypatch-msg", "pre-commit"]


def test_a_git_hook_already_in_the_hooks_dir_is_named_when_the_path_is_unset():
    got = hooks_plan.plan(**plan_inputs(hooks_dir_names=["pre-commit"]))

    assert got == planned(git_hooks_files=[".git/hooks/pre-commit"])


def test_a_hook_sample_is_not_named():
    got = hooks_plan.plan(**plan_inputs(hooks_dir_names=["pre-commit.sample"]))

    assert got == planned()


def test_git_hooks_are_named_under_the_hooks_dir_given():
    got = hooks_plan.plan(
        **plan_inputs(hooks_dir_names=["pre-commit"], hooks_dir="/shared/hooks")
    )

    assert got == planned(git_hooks_files=["/shared/hooks/pre-commit"])


def test_a_replaced_hooks_path_still_names_the_git_hooks_that_stop_running():
    got = hooks_plan.plan(
        **plan_inputs(hooks_path_now=".husky", hooks_dir_names=["pre-commit"])
    )

    assert got == planned(
        core_hooks_path=core_hooks_path(now=".husky", status="replaces"),
        git_hooks_files=[".git/hooks/pre-commit"],
    )


def test_git_hooks_are_not_named_when_the_hooks_path_is_already_beads_hooks():
    got = hooks_plan.plan(
        **plan_inputs(hooks_path_now=".beads/hooks", hooks_dir_names=["pre-commit"])
    )

    assert got == planned(
        core_hooks_path=core_hooks_path(now=".beads/hooks", status="keep")
    )


def test_a_bad_settings_file_becomes_the_plan_error_with_nothing_else_planned():
    got = hooks_plan.plan(
        **plan_inputs(hooks_dir_names=["pre-commit"], settings_text="{not json")
    )

    assert error_as(got, "cannot read .claude/settings.json") == planned(
        error="cannot read .claude/settings.json",
        git_hooks_files=[],
        session_hook=None,
    )


def test_a_missing_settings_file_plans_a_created_file_holding_only_the_session_hook():
    got = hooks_plan.session_hook(None)

    assert got == session_hook(status="create", settings_after=only_session_hook_file())


def test_a_present_session_hook_is_kept_and_not_added_twice():
    assert hooks_plan.session_hook(only_session_hook_file()) == session_hook()


def test_a_session_hook_among_other_session_start_entries_is_kept():
    text = settings_text(
        {
            "hooks": {
                "SessionStart": [
                    {"matcher": "", "hooks": [{"type": "command", "command": "other"}]},
                    {
                        "matcher": "startup",
                        "hooks": [
                            {"type": "command", "command": "first"},
                            {"type": "command", "command": PRIME},
                        ],
                    },
                ]
            }
        }
    )

    assert hooks_plan.session_hook(text) == session_hook()


def test_a_pre_tool_use_hook_is_kept_when_the_session_hook_is_added():
    pre_tool = [{"matcher": "Bash", "hooks": [{"type": "command", "command": "lint"}]}]
    text = settings_text({"hooks": {"PreToolUse": pre_tool}})

    got = hooks_plan.session_hook(text)

    assert got == session_hook(
        status="add",
        settings_after=settings_text(
            {"hooks": {"PreToolUse": pre_tool, "SessionStart": [prime_entry()]}}
        ),
    )


def test_a_session_start_entry_is_appended_after_the_existing_ones():
    other = {"matcher": "", "hooks": [{"type": "command", "command": "other"}]}
    text = settings_text({"model": "opus", "hooks": {"SessionStart": [other]}})

    got = hooks_plan.session_hook(text)

    assert got == session_hook(
        status="add",
        settings_after=settings_text(
            {"model": "opus", "hooks": {"SessionStart": [other, prime_entry()]}}
        ),
    )


def test_the_hooks_key_is_created_when_the_file_has_none():
    text = settings_text({"model": "opus"})

    got = hooks_plan.session_hook(text)

    assert got == session_hook(
        status="add",
        settings_after=settings_text(
            {"model": "opus", "hooks": {"SessionStart": [prime_entry()]}}
        ),
    )


def test_a_prime_hook_under_pre_compact_only_does_not_count_as_the_session_hook():
    pre_compact = [prime_entry()]
    text = settings_text({"hooks": {"PreCompact": pre_compact}})

    got = hooks_plan.session_hook(text)

    assert got == session_hook(
        status="add",
        settings_after=settings_text(
            {"hooks": {"PreCompact": pre_compact, "SessionStart": [prime_entry()]}}
        ),
    )


def test_the_prime_command_text_in_a_field_that_is_not_a_command_does_not_count():
    noted = {
        "matcher": PRIME,
        "hooks": [{"type": "command", "command": "other", "note": PRIME}],
    }
    text = settings_text({"hooks": {"SessionStart": [noted]}})

    got = hooks_plan.session_hook(text)

    assert got == session_hook(
        status="add",
        settings_after=settings_text(
            {"hooks": {"SessionStart": [noted, prime_entry()]}}
        ),
    )


def test_a_command_that_only_contains_the_prime_command_does_not_count():
    longer = {
        "matcher": "",
        "hooks": [{"type": "command", "command": PRIME + " --extra"}],
    }
    text = settings_text({"hooks": {"SessionStart": [longer]}})

    got = hooks_plan.session_hook(text)

    assert got == session_hook(
        status="add",
        settings_after=settings_text(
            {"hooks": {"SessionStart": [longer, prime_entry()]}}
        ),
    )


@pytest.mark.parametrize(
    "text",
    [
        pytest.param("{not json", id="invalid json"),
        pytest.param("", id="empty text"),
        pytest.param("[]\n", id="a top level that is not an object"),
        pytest.param('{"hooks": []}\n', id="hooks that is not an object"),
        pytest.param(
            '{"hooks": {"SessionStart": {}}}\n',
            id="a SessionStart that is not a list",
        ),
    ],
)
def test_a_settings_file_that_cannot_be_used_raises_naming_the_file(text):
    with pytest.raises(ValueError, match="^cannot read .claude/settings.json"):
        hooks_plan.session_hook(text)
