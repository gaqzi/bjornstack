"""What a real `bd init` writes into CLAUDE.md and .claude/settings.json matches the state the installer tests start from.

The installer tests start from literals (a.BEADS_SECTION, a.bd_init_settings()).
These cases fail when bd init writes something different, so those tests would
stop proving the real thing; the literals are then updated from the failure.
They read the files the real_bd_template fixture's single `bd init` already
wrote, read-only, and run no second init.
"""

import json
from dataclasses import dataclass

from project_setup import a
from project_setup.a.beads_init import HOOK_COMMAND, beads_section

HEADING = "## Beads Issue Tracker"


@dataclass(frozen=True)
class BeadsSection:
    heading_present: bool
    text: str


def read_beads_section(claude_md):
    text = beads_section(claude_md)
    return BeadsSection(heading_present=HEADING in text.splitlines(), text=text)


@dataclass(frozen=True)
class SessionStart:
    hooks: list
    runs_bd_prime: bool


def session_start(settings_json):
    hooks = json.loads(settings_json)["hooks"]["SessionStart"]
    commands = [h["command"] for group in hooks for h in group["hooks"]]
    return SessionStart(hooks=hooks, runs_bd_prime=HOOK_COMMAND in commands)


def test_the_beads_section_bd_init_writes_is_the_one_the_installer_tests_start_from(
    real_bd_template,
):
    real = (real_bd_template / "CLAUDE.md").read_text()

    assert read_beads_section(real) == BeadsSection(
        heading_present=True, text=a.BEADS_SECTION
    )


def test_the_session_start_hook_bd_init_writes_is_the_one_the_installer_tests_start_from(
    real_bd_template,
):
    real = (real_bd_template / ".claude" / "settings.json").read_text()

    hooks = json.loads(a.bd_init_settings())["hooks"]["SessionStart"]
    assert session_start(real) == SessionStart(hooks=hooks, runs_bd_prime=True)
