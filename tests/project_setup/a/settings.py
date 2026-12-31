"""A project's .claude/settings.json as it stands before an install."""

from project_setup.a.beads_init import bd_init_settings

HOOKLESS = (
    '{"hooks":{"SessionStart":[{"hooks":[{"type":"command","command":"bd prime"}]}]}}'
)
HOOK_UNDER_PRE_COMPACT = (
    '{"hooks":{"SessionStart":[{"hooks":[{"type":"command","command":"bd prime"}]}],'
    '"PreCompact":[{"hooks":[{"type":"command","command":"bd prime --hook-json"}]}]}}'
)
HOOK_TEXT_IN_OTHER_FIELDS = (
    '{"hooks":{"SessionStart":[{"matcher":"bd prime --hook-json","hooks":'
    '[{"type":"command","command":"bd prime","description":"bd prime --hook-json"}]}]}}'
)
PRE_TOOL_USE_ONLY = (
    '{"hooks":{"PreToolUse":[{"matcher":"Bash","hooks":'
    '[{"type":"command","command":"./check.sh"}]}]}}'
)


class SettingsBuilder:
    def __init__(self):
        self._text = bd_init_settings()

    def hookless(self):
        """No SessionStart hook for bd; the file has no trailing newline."""
        self._text = HOOKLESS
        return self

    def hook_under_pre_compact(self):
        self._text = HOOK_UNDER_PRE_COMPACT
        return self

    def hook_text_in_other_fields(self):
        """ "bd prime --hook-json" appears in matcher and description, not in command."""
        self._text = HOOK_TEXT_IN_OTHER_FIELDS
        return self

    def pre_tool_use_only(self):
        """A PreToolUse hook of the project's own and no SessionStart hook."""
        self._text = PRE_TOOL_USE_ONLY
        return self

    def build(self):
        return self._text


def settings():
    return SettingsBuilder()
