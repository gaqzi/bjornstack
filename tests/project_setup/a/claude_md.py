"""A project's CLAUDE.md as it stands before an install: what bd init wrote, plus an old section."""

from project_setup.a.beads_init import BEADS_BEGIN, bd_init_claude_md

OLD_SECTION_IN_MIDDLE = (
    "\n## BEADS WITH DECISIONS\nOld text.\n\n## Build\nBuild with make.\n"
)
OLD_SECTION_LAST = "\n## BEADS WITH DECISIONS\nOld text.\n"
ONLY_BUILD_SECTION = "\n## Build\nBuild with make.\n"
OLD_SECTION_WITH_FENCE = "\n## BEADS WITH DECISIONS\n```\n# comment\n```\nOld text.\n\n## Build\nBuild with make.\n"


class ClaudeMdBuilder:
    def __init__(self):
        self._text = bd_init_claude_md()

    def old_section_in_middle(self):
        """An old BEADS WITH DECISIONS section ("Old text.") with a ## Build section after it."""
        self._text += OLD_SECTION_IN_MIDDLE
        return self

    def old_section_last(self):
        self._text += OLD_SECTION_LAST
        return self

    def only_build_section(self):
        """No BEADS WITH DECISIONS section, only ## Build."""
        self._text += ONLY_BUILD_SECTION
        return self

    def old_section_just_before_beads_markers(self):
        start = self._text.index(BEADS_BEGIN)
        self._text = (
            self._text[:start]
            + "## BEADS WITH DECISIONS\nOld text.\n\n"
            + self._text[start:]
        )
        return self

    def old_section_with_fenced_code_block(self):
        """The old section holds a fenced code block whose content is a "# comment" line."""
        self._text += OLD_SECTION_WITH_FENCE
        return self

    def build(self):
        return self._text


def claude_md():
    return ClaudeMdBuilder()
