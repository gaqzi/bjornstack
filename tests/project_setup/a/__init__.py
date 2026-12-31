"""The suite's model of the application: builders for every real object."""

from project_setup.a.areas import areas, areas_file
from project_setup.a.bead import bead
from project_setup.a.beads_config import beads_config
from project_setup.a.beads_init import (
    BEADS_SECTION,
    bd_init_claude_md,
    bd_init_settings,
)
from project_setup.a.claude_md import claude_md
from project_setup.a.decision import decision, jsonl
from project_setup.a.decisions_index import empty_index
from project_setup.a.fmt_repo import fmt_repo
from project_setup.a.local_script import local_decisions
from project_setup.a.release_chain import release_chain
from project_setup.a.release_fmt_repo import PINNED, release_fmt_repo
from project_setup.a.repo import repo
from project_setup.a.settings import settings

__all__ = [
    "BEADS_SECTION",
    "PINNED",
    "areas",
    "areas_file",
    "bd_init_claude_md",
    "bd_init_settings",
    "bead",
    "beads_config",
    "claude_md",
    "decision",
    "empty_index",
    "fmt_repo",
    "jsonl",
    "local_decisions",
    "release_chain",
    "release_fmt_repo",
    "repo",
    "settings",
]
