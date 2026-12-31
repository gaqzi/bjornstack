"""Static unit test: the design skills send their lookups to the scout.

It reads three SKILL.md files and starts no process.
"""

from pathlib import Path

SKILLS = Path(__file__).parents[2] / "plugin" / "skills"

SENTENCE = "Send your lookups to the bjornstack:scout agent."


def times_said(skill):
    """How often SKILL.md says the sentence, its line breaks read as spaces."""
    return " ".join((SKILLS / skill / "SKILL.md").read_text().split()).count(SENTENCE)


def test_each_design_skill_names_the_scout_once():
    got = {
        "feature-design": times_said("feature-design"),
        "story-definition": times_said("story-definition"),
        "triage": times_said("triage"),
    }

    assert got == {"feature-design": 1, "story-definition": 1, "triage": 1}
