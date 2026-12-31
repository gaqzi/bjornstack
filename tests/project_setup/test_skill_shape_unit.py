"""Static unit tests of the project-setup skill's shape.

Static: these read SKILL.md, evals/evals.json, DESIGN.md and the two plugin
manifests and start no process. They prove the skill's shape holds
together. The shipped files are the proof; the two rules
with a branch (the frontmatter span, the DESIGN.md heading match) also have
a test over an inline literal.
"""

import json
import re
from dataclasses import dataclass

from project_setup.scripts import REPO_ROOT, SKILL_DIR

PLUGIN_JSON = REPO_ROOT / "plugin" / ".claude-plugin" / "plugin.json"
MARKETPLACE_JSON = REPO_ROOT / ".claude-plugin" / "marketplace.json"


def frontmatter(text):
    """The lines between the first two --- lines."""
    lines = text.split("\n")
    end = lines.index("---", 1)
    return lines[1:end]


def design_headings(text):
    found = (
        re.match(r"#+ +(Decisions|Lessons|Acceptance|Open questions)", line)
        for line in text.split("\n")
    )
    return sorted(m.group(1) for m in found if m)


@dataclass(frozen=True)
class SkillMd:
    name: str
    disable_model_invocation_lines: int
    names_install: bool
    names_update: bool


def skill_md(text):
    front = frontmatter(text)
    return SkillMd(
        name=next(
            line.removeprefix("name:").strip()
            for line in front
            if line.startswith("name:")
        ),
        disable_model_invocation_lines=front.count("disable-model-invocation: true"),
        names_install="/bjornstack:project-setup install" in text,
        names_update="/bjornstack:project-setup update" in text,
    )


def eval_entries():
    return json.loads((SKILL_DIR / "evals" / "evals.json").read_text())["evals"]


def test_frontmatter_is_the_span_between_the_first_two_rules():
    got = frontmatter("---\nname: x\n---\nbody\n---\n")

    assert got == ["name: x"]


def test_design_headings_match_at_any_level_and_ignore_others():
    got = design_headings(
        "# Decisions\n### Lessons\n## Other\ntext Acceptance\n## Open questions later\n"
    )

    assert got == ["Decisions", "Lessons", "Open questions"]


def test_skill_md_names_the_skill_blocks_model_invocation_and_names_both_commands():
    got = skill_md((SKILL_DIR / "SKILL.md").read_text())

    assert got == SkillMd("project-setup", 1, True, True)


def test_the_evals_hold_one_eval_named_no_areas_with_its_one_script_graded_assertion():
    got = [
        {"name": e["name"], "script_graded": e["script_graded"]} for e in eval_entries()
    ]

    assert got == [
        {
            "name": "no-areas",
            "script_graded": [".beads/workflow-project-setup.json does not exist"],
        }
    ]


def test_the_no_areas_eval_lists_files_and_all_of_them_exist_under_the_skill():
    files = next(e["files"] for e in eval_entries() if e["name"] == "no-areas")

    got = (len(files) > 0, [f for f in files if not (SKILL_DIR / f).exists()])

    assert got == (True, [])


def test_design_md_has_exactly_the_four_headings():
    got = design_headings((SKILL_DIR / "DESIGN.md").read_text())

    assert got == ["Acceptance", "Decisions", "Lessons", "Open questions"]


def test_both_bjornstack_plugin_descriptions_say_project_setup():
    plugin = json.loads(PLUGIN_JSON.read_text())["description"]
    market = [
        p["description"]
        for p in json.loads(MARKETPLACE_JSON.read_text())["plugins"]
        if p["name"] == "bjornstack"
    ]

    got = [
        bool(re.search("project setup", d, re.IGNORECASE)) for d in [plugin, *market]
    ]

    assert got == [True, True]
