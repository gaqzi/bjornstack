"""Static unit test of the scout agent's frontmatter.

It reads plugin/agents/scout.md and starts no process. What the description
and body say is checked by reading the diff, not by matching phrases.
"""

from pathlib import Path

SCOUT = Path(__file__).parents[2] / "plugin" / "agents" / "scout.md"


def frontmatter(text):
    """The key: value lines between the first two --- lines."""
    lines = text.split("\n")
    end = lines.index("---", 1)
    return dict(line.split(": ", 1) for line in lines[1:end])


def test_scout_is_haiku_at_low_effort_with_only_the_lookup_tools():
    front = frontmatter(SCOUT.read_text())
    del front["description"]

    assert front == {
        "name": "scout",
        "model": "haiku",
        "effort": "low",
        "tools": "Read, Grep, Glob, Bash",
    }
