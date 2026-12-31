"""Solitary unit tests of the pure functions in the project-setup backup-plan script.

dolt_url, remote_status, sync_remote_of and plan take plain values and return
plain values; nothing is read or mocked.
The state under test of plan() is its arguments (spread into the call) and its
result dict. Each nested group of the result has its own factory.
Messages are only pinned by the fragment the story names (`error_as`).
"""

import json

import pytest

from project_setup.scripts import load_skill_script

backup_plan = load_skill_script("backup-plan")

SSH_ORIGIN = "git@github.com:me/shop.git"
SSH_DOLT = "git+ssh://git@github.com/me/shop.git"
HTTPS_ORIGIN = "https://github.com/me/shop.git"
HTTPS_DOLT = "git+https://github.com/me/shop.git"
OTHER_DOLT = "git+ssh://git@example.org/old/other.git"
PLAIN_URL = "git@example.org:me/backup.git"
PLAIN_DOLT = "git+ssh://git@example.org/me/backup.git"


def config_with_sync_remote(url):
    return f'# issue-prefix: ""\nsync:\n    remote: "{url}"\n'


def plan_inputs(**overrides):
    clean = {
        "origin": SSH_ORIGIN,
        "remote_arg": None,
        "remote_now": None,
        "config_text": '# issue-prefix: ""\n',
    }
    return {**clean, **overrides}


def remote(**overrides):
    clean = {"name": "origin", "wanted": SSH_DOLT, "now": None, "status": "add"}
    return {**clean, **overrides}


def sync_remote(**overrides):
    clean = {"key": "sync.remote", "wanted": SSH_DOLT, "now": None, "status": "add"}
    return {**clean, **overrides}


def planned(**overrides):
    clean = {
        "error": None,
        "origin": SSH_ORIGIN,
        "remote": remote(),
        "sync_remote": sync_remote(),
    }
    return {**clean, **overrides}


def error_as(result, fragment):
    """The result with its error replaced by `fragment` when the error contains it."""
    error = result["error"] or ""
    return {**result, "error": fragment if fragment in error else error}


def test_a_git_origin_and_no_dolt_remote_plans_adding_both_from_the_origin():
    assert backup_plan.plan(**plan_inputs()) == planned()


@pytest.mark.parametrize(
    "url, want",
    [
        pytest.param(SSH_ORIGIN, SSH_DOLT, id="scp-like with user"),
        pytest.param(
            "github.com:me/shop.git",
            "git+ssh://github.com/me/shop.git",
            id="scp-like without user",
        ),
        pytest.param("ssh://git@github.com/me/shop.git", SSH_DOLT, id="ssh url"),
        pytest.param(HTTPS_ORIGIN, HTTPS_DOLT, id="https url"),
        pytest.param(
            "http://example.org/me/shop.git",
            "git+http://example.org/me/shop.git",
            id="http url",
        ),
        pytest.param(SSH_DOLT, SSH_DOLT, id="git+ssh already"),
        pytest.param(HTTPS_DOLT, HTTPS_DOLT, id="git+https already"),
        pytest.param(
            "git+http://example.org/x.git",
            "git+http://example.org/x.git",
            id="git+http already",
        ),
        pytest.param(
            "/srv/git/shop.git",
            "git+file:///srv/git/shop.git",
            id="absolute local path",
        ),
        pytest.param(
            "file:///srv/git/shop.git",
            "git+file:///srv/git/shop.git",
            id="file url",
        ),
        pytest.param("../shop.git", None, id="relative local path"),
        pytest.param("", None, id="empty"),
    ],
)
def test_dolt_url_follows_the_transport_of_the_url_or_is_none_for_a_relative_path(
    url, want
):
    assert backup_plan.dolt_url(url) == want


@pytest.mark.parametrize(
    "wanted, now, want",
    [
        pytest.param(SSH_DOLT, None, "add", id="nothing there"),
        pytest.param(SSH_DOLT, SSH_DOLT, "keep", id="the same"),
        pytest.param(SSH_DOLT, OTHER_DOLT, "replaces", id="another"),
    ],
)
def test_remote_status_compares_the_wanted_url_with_the_current_one(wanted, now, want):
    assert backup_plan.remote_status(wanted, now) == want


@pytest.mark.parametrize(
    "config_text, want",
    [
        pytest.param(
            'sync:\n    remote: "git+ssh://h/p.git"\n',
            "git+ssh://h/p.git",
            id="quoted, as bd writes it",
        ),
        pytest.param(
            "sync:\n    remote: git+ssh://h/p.git\n", "git+ssh://h/p.git", id="unquoted"
        ),
        pytest.param(
            'dolt:\n    shared-server: true\nsync:\n    remote: "git+ssh://h/p.git"\n',
            "git+ssh://h/p.git",
            id="after another block",
        ),
        pytest.param(
            'sync:\n    remote: "git+ssh://h/p.git"\ndolt:\n    shared-server: true\n',
            "git+ssh://h/p.git",
            id="before another block",
        ),
        pytest.param(
            '# sync:\n#     remote: "git+ssh://h/p.git"\n', None, id="commented out"
        ),
        pytest.param(
            'sync:\n    # remote: "git+ssh://h/p.git"\n',
            None,
            id="remote commented under sync",
        ),
        pytest.param(
            'dolt:\n    remote: "git+ssh://h/p.git"\n',
            None,
            id="remote under another block",
        ),
        pytest.param('# issue-prefix: ""\n', None, id="no sync block"),
        pytest.param("", None, id="empty config"),
    ],
)
def test_sync_remote_of_reads_remote_under_the_sync_block_ignoring_comments(
    config_text, want
):
    assert backup_plan.sync_remote_of(config_text) == want


@pytest.mark.parametrize(
    "inputs, want",
    [
        pytest.param(
            plan_inputs(origin=HTTPS_ORIGIN),
            planned(
                origin=HTTPS_ORIGIN,
                remote=remote(wanted=HTTPS_DOLT),
                sync_remote=sync_remote(wanted=HTTPS_DOLT),
            ),
            id="https origin",
        ),
        pytest.param(
            plan_inputs(
                remote_now=SSH_DOLT, config_text=config_with_sync_remote(SSH_DOLT)
            ),
            planned(
                remote=remote(now=SSH_DOLT, status="keep"),
                sync_remote=sync_remote(now=SSH_DOLT, status="keep"),
            ),
            id="kept",
        ),
        pytest.param(
            plan_inputs(
                remote_now=OTHER_DOLT, config_text=config_with_sync_remote(OTHER_DOLT)
            ),
            planned(
                remote=remote(now=OTHER_DOLT, status="replaces"),
                sync_remote=sync_remote(now=OTHER_DOLT, status="replaces"),
            ),
            id="replaces",
        ),
        pytest.param(
            plan_inputs(remote_now=SSH_DOLT),
            planned(remote=remote(now=SSH_DOLT, status="keep")),
            id="remote set sync remote missing",
        ),
        pytest.param(
            plan_inputs(origin=None),
            planned(
                origin=None,
                remote=remote(wanted=None, status="ask"),
                sync_remote=sync_remote(wanted=None, status="ask"),
            ),
            id="no origin asks",
        ),
        pytest.param(
            plan_inputs(
                origin=None,
                remote_arg="skip",
                remote_now=OTHER_DOLT,
                config_text=config_with_sync_remote(OTHER_DOLT),
            ),
            planned(
                origin=None,
                remote=remote(wanted=None, now=OTHER_DOLT, status="skip"),
                sync_remote=sync_remote(wanted=None, now=OTHER_DOLT, status="skip"),
            ),
            id="no origin skip",
        ),
        pytest.param(
            plan_inputs(origin=None, remote_arg=PLAIN_URL),
            planned(
                origin=None,
                remote=remote(wanted=PLAIN_DOLT),
                sync_remote=sync_remote(wanted=PLAIN_DOLT),
            ),
            id="no origin url",
        ),
        pytest.param(
            plan_inputs(
                origin=None,
                remote_arg=PLAIN_DOLT,
                remote_now=PLAIN_DOLT,
                config_text=config_with_sync_remote(PLAIN_DOLT),
            ),
            planned(
                origin=None,
                remote=remote(wanted=PLAIN_DOLT, now=PLAIN_DOLT, status="keep"),
                sync_remote=sync_remote(
                    wanted=PLAIN_DOLT, now=PLAIN_DOLT, status="keep"
                ),
            ),
            id="no origin url kept",
        ),
        pytest.param(
            plan_inputs(origin=None, remote_arg=PLAIN_URL, remote_now=OTHER_DOLT),
            planned(
                origin=None,
                remote=remote(wanted=PLAIN_DOLT, now=OTHER_DOLT, status="replaces"),
                sync_remote=sync_remote(wanted=PLAIN_DOLT),
            ),
            id="no origin url replaces",
        ),
        pytest.param(
            plan_inputs(origin=None, remote_now=OTHER_DOLT),
            planned(
                origin=None,
                remote=remote(wanted=OTHER_DOLT, now=OTHER_DOLT, status="keep"),
                sync_remote=sync_remote(wanted=OTHER_DOLT),
            ),
            id="no origin and a remote now keeps it and adds the missing sync remote",
        ),
        pytest.param(
            plan_inputs(
                origin=None,
                remote_now=OTHER_DOLT,
                config_text=config_with_sync_remote(OTHER_DOLT),
            ),
            planned(
                origin=None,
                remote=remote(wanted=OTHER_DOLT, now=OTHER_DOLT, status="keep"),
                sync_remote=sync_remote(
                    wanted=OTHER_DOLT, now=OTHER_DOLT, status="keep"
                ),
            ),
            id="no origin and a remote now with a matching sync remote keeps both",
        ),
        pytest.param(
            plan_inputs(
                origin=None,
                remote_now=OTHER_DOLT,
                config_text=config_with_sync_remote(PLAIN_DOLT),
            ),
            planned(
                origin=None,
                remote=remote(wanted=OTHER_DOLT, now=OTHER_DOLT, status="keep"),
                sync_remote=sync_remote(
                    wanted=OTHER_DOLT, now=PLAIN_DOLT, status="replaces"
                ),
            ),
            id="no origin and a remote now replaces a different sync remote",
        ),
    ],
)
def test_plan_follows_the_origin_or_the_answer_for_both_remotes(inputs, want):
    assert backup_plan.plan(**inputs) == want


@pytest.mark.parametrize(
    "inputs",
    [
        pytest.param(plan_inputs(origin="../shop.git"), id="relative origin"),
    ],
)
def test_an_origin_with_no_dolt_form_is_an_error_naming_the_git_origin_and_wants_nothing(
    inputs,
):
    result = backup_plan.plan(**inputs)

    assert (
        error_as(result, "git origin")["error"],
        result["remote"]["wanted"],
        result["sync_remote"]["wanted"],
    ) == ("git origin", None, None)


@pytest.mark.parametrize(
    "inputs, want",
    [
        pytest.param(
            plan_inputs(origin="/srv/git/shop.git"),
            planned(
                origin="/srv/git/shop.git",
                remote=remote(wanted="git+file:///srv/git/shop.git"),
                sync_remote=sync_remote(wanted="git+file:///srv/git/shop.git"),
            ),
            id="absolute local path origin",
        ),
        pytest.param(
            plan_inputs(origin="file:///srv/git/shop.git"),
            planned(
                origin="file:///srv/git/shop.git",
                remote=remote(wanted="git+file:///srv/git/shop.git"),
                sync_remote=sync_remote(wanted="git+file:///srv/git/shop.git"),
            ),
            id="file url origin",
        ),
    ],
)
def test_a_local_origin_gives_a_git_file_remote(inputs, want):
    assert backup_plan.plan(**inputs) == want


@pytest.mark.parametrize("remote_arg", [PLAIN_URL, "skip"])
def test_a_remote_answer_with_a_git_origin_is_an_error_because_the_remote_follows_the_origin(
    remote_arg,
):
    result = backup_plan.plan(**plan_inputs(remote_arg=remote_arg))

    assert (error_as(result, "origin")["error"], result["remote"]["wanted"]) == (
        "origin",
        None,
    )


def test_a_remote_answer_that_is_a_relative_path_is_an_error_and_wants_nothing():
    result = backup_plan.plan(**plan_inputs(origin=None, remote_arg="../b.git"))

    assert (
        result["error"] is not None,
        result["remote"]["wanted"],
        result["sync_remote"]["wanted"],
    ) == (True, None, None)


TOKEN_URLS = [
    pytest.param(
        "https://x-access-token:ghp_secret@github.com/me/shop.git",
        id="https user and token",
    ),
    pytest.param("https://ghp_secret@github.com/me/shop.git", id="https token as user"),
    pytest.param(
        "ssh://git:hunter2@example.org/me/shop.git", id="ssh user and password"
    ),
    pytest.param(
        "git+https://u:ghp_secret@github.com/me/shop.git", id="git+https user and token"
    ),
]


@pytest.mark.parametrize("url", TOKEN_URLS)
def test_a_url_with_a_password_or_token_has_credentials(url):
    assert backup_plan.has_credentials(url) is True


@pytest.mark.parametrize(
    "url",
    [
        pytest.param(SSH_ORIGIN, id="scp-like"),
        pytest.param("ssh://git@github.com/me/shop.git", id="ssh with a bare user"),
        pytest.param(HTTPS_ORIGIN, id="https with no user"),
        pytest.param("/srv/git/shop.git", id="absolute path"),
    ],
)
def test_a_url_with_no_password_or_token_has_no_credentials(url):
    assert backup_plan.has_credentials(url) is False


@pytest.mark.parametrize("url", TOKEN_URLS)
def test_an_origin_with_credentials_is_an_error_that_does_not_repeat_it_and_hides_it(
    url,
):
    result = backup_plan.plan(**plan_inputs(origin=url))

    assert result == planned(
        error=(
            "the git origin carries a password or token in its "
            "url; use an ssh url or a credential helper instead"
        ),
        origin=None,
        remote=remote(wanted=None, status="skip"),
        sync_remote=sync_remote(wanted=None, status="skip"),
    )


@pytest.mark.parametrize("url", TOKEN_URLS)
def test_a_remote_answer_with_credentials_is_an_error_that_does_not_repeat_it(url):
    result = backup_plan.plan(**plan_inputs(origin=None, remote_arg=url))

    assert "ghp_secret" not in (result["error"] or "") + json.dumps(result)
    assert result["remote"]["wanted"] is None


@pytest.mark.parametrize(
    "config_text",
    [
        pytest.param("sync: {remote: git+ssh://h/p.git}\n", id="flow-form sync block"),
        pytest.param("sync:\n    remote: [a]\n", id="flow-form remote"),
        pytest.param(
            'sync:\n    remote: "git+ssh://h/a.git"\n    remote: "git+ssh://h/b.git"\n',
            id="remote twice",
        ),
    ],
)
def test_a_sync_block_that_cannot_be_read_is_an_error_and_wants_nothing(config_text):
    result = backup_plan.plan(**plan_inputs(config_text=config_text))

    assert result == planned(
        error="cannot read .beads/config.yaml: sync",
        remote=remote(wanted=None, status="skip"),
        sync_remote=sync_remote(wanted=None, status="skip"),
    )


@pytest.mark.parametrize("remote_arg", ["../b.git", "b.git"])
def test_the_no_dolt_form_error_lists_the_forms_that_have_one(remote_arg):
    result = backup_plan.plan(**plan_inputs(origin=None, remote_arg=remote_arg))

    assert "an absolute path" in result["error"]


DOLT_TOKEN_URL = "git+https://u:ghp_secret@github.com/me/shop.git"


def test_an_existing_dolt_remote_with_a_token_is_an_error_naming_it_and_is_not_shown():
    result = backup_plan.plan(**plan_inputs(origin=None, remote_now=DOLT_TOKEN_URL))

    assert result == planned(
        error=(
            "the existing dolt remote carries a password or token in its "
            "url; use an ssh url or a credential helper instead"
        ),
        origin=None,
        remote=remote(wanted=None, now=None, status="skip"),
        sync_remote=sync_remote(wanted=None, status="skip"),
    )


def test_an_existing_dolt_remote_with_a_token_is_not_shown_beside_a_clean_origin():
    result = backup_plan.plan(**plan_inputs(remote_now=DOLT_TOKEN_URL))

    assert "ghp_secret" not in json.dumps(result)


def test_a_remote_answer_with_a_token_is_an_error_naming_remote():
    result = backup_plan.plan(
        **plan_inputs(origin=None, remote_arg="https://u:ghp_secret@h/p.git")
    )

    assert result["error"].startswith("--remote carries a password or token")
