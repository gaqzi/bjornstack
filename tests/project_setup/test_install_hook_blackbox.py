"""Black-box tests of the SessionStart hook warning of script/install.

Black-box only, with no unit layer beneath it: the warning is a jq test
inside an sh script, so the installer is run as a subprocess against a repo
built in tmp_path. The run is bounded (see installer.py), so a hang on a
FIFO settings file fails the row with exit code 124 instead of hanging.

The first test is the invariant: the settings bd init wrote hold the hook,
so no warning is printed. The table holds every way the hook can be
missing. Each state reads the settings kind and hook count back before the
install, so the untouched row is the one where the hook must be found and
an absence check cannot pass on a failed setup.
"""

from dataclasses import dataclass, replace

import pytest

from project_setup import a
from project_setup.a.beads_init import HOOK_COMMAND
from project_setup.installer import install_with_areas
from project_setup.readback import SettingsState, lines_holding, settings_state

pytestmark = pytest.mark.slow

WARNING = 'SessionStart hook "bd prime --hook-json" not found in .claude/settings.json'
HOOKLESS = a.settings().hookless().build()
HOOK_UNDER_PRE_COMPACT = a.settings().hook_under_pre_compact().build()
HOOK_TEXT_IN_OTHER_FIELDS = a.settings().hook_text_in_other_fields().build()


@dataclass(frozen=True)
class HookCheck:
    settings_kind_before: str
    hook_lines_before: int
    exit_code: int
    warning_lines: int
    session_start_lines: int
    first_line_starts_with_installed_release: bool
    settings_after: SettingsState


def hook_check(**overrides):
    return replace(
        HookCheck(
            settings_kind_before="file",
            hook_lines_before=1,
            exit_code=0,
            warning_lines=0,
            session_start_lines=0,
            first_line_starts_with_installed_release=True,
            settings_after=SettingsState("file", a.bd_init_settings()),
        ),
        **overrides,
    )


def install_and_observe(root, start):
    start.build(root)
    before = settings_state(root)

    ran = install_with_areas(root)

    return HookCheck(
        settings_kind_before=before.kind,
        hook_lines_before=lines_holding(before.text, HOOK_COMMAND),
        exit_code=ran.exit_code,
        warning_lines=lines_holding(ran.output, WARNING),
        session_start_lines=lines_holding(ran.output, "SessionStart hook"),
        first_line_starts_with_installed_release=ran.output.startswith(
            "installed release "
        ),
        settings_after=settings_state(root),
    )


def test_the_hook_bd_init_wrote_is_not_reported_and_the_settings_are_left_alone(
    tmp_path,
):
    got = install_and_observe(tmp_path / "repo", a.repo())

    assert got == hook_check()


MISSING_HOOK = [
    pytest.param(
        a.repo().with_settings(HOOKLESS),
        hook_check(
            hook_lines_before=0,
            warning_lines=1,
            session_start_lines=1,
            settings_after=SettingsState("file", HOOKLESS),
        ),
        id="settings without the hook are reported and left alone",
    ),
    pytest.param(
        a.repo().without_settings(),
        hook_check(
            settings_kind_before="absent",
            hook_lines_before=0,
            warning_lines=1,
            session_start_lines=1,
            settings_after=SettingsState("absent", None),
        ),
        id="a missing settings file is reported and stays missing",
    ),
    pytest.param(
        a.repo().with_settings(HOOK_UNDER_PRE_COMPACT),
        hook_check(
            warning_lines=1,
            session_start_lines=1,
            settings_after=SettingsState("file", HOOK_UNDER_PRE_COMPACT),
        ),
        id="the hook under another event is reported",
    ),
    pytest.param(
        a.repo().with_settings(HOOK_TEXT_IN_OTHER_FIELDS),
        hook_check(
            warning_lines=1,
            session_start_lines=1,
            settings_after=SettingsState("file", HOOK_TEXT_IN_OTHER_FIELDS),
        ),
        id="the hook text in a non-command field is reported",
    ),
    pytest.param(
        a.repo().with_fifo_settings(),
        hook_check(
            settings_kind_before="fifo",
            hook_lines_before=0,
            warning_lines=1,
            session_start_lines=1,
            settings_after=SettingsState("fifo", None),
        ),
        id="a settings file that is a FIFO is reported without hanging",
    ),
]


@pytest.mark.parametrize("start, want", MISSING_HOOK)
def test_an_install_reports_a_missing_hook_and_leaves_the_settings_alone(
    tmp_path, start, want
):
    got = install_and_observe(tmp_path / "repo", start)

    assert got == want
