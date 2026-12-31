"""What a real `bd init` writes into a fresh repo, as literals.

Extracted from one run of `bd init --non-interactive` (bd embedded mode).
tests/project_setup/contract/ holds the test that compares a real run to
this file. It pins exactly two parts: the BEADS INTEGRATION section of
CLAUDE.md and the SessionStart hook in settings.json. The rest of the file
(the intro, the sections after bd's) is unpinned filler. When bd changes
either pinned part, that test fails and the literal is updated from it.
"""

BEADS_BEGIN = "<!-- BEGIN BEADS INTEGRATION"
BEADS_END = "<!-- END BEADS INTEGRATION -->"
HOOK_COMMAND = "bd prime --hook-json"

CLAUDE_MD_INTRO = """\
# Project Instructions for AI Agents

This file provides instructions and context for AI coding agents working on this project.

"""

# From the BEGIN marker line through the END marker line, as bd init writes it.
BEADS_SECTION = """\
<!-- BEGIN BEADS INTEGRATION v:1 profile:minimal hash:cdcea925 -->
## Beads Issue Tracker

This project uses **bd (beads)** for issue tracking. Run `bd prime` to see full workflow context and commands.

### Quick Reference

```bash
bd ready              # Find available work
bd show <id>          # View issue details
bd update <id> --claim  # Claim work
bd close <id>         # Complete work
```

### Rules

- Use `bd` for ALL task tracking — do NOT use TodoWrite, TaskCreate, or markdown TODO lists
- Run `bd prime` for detailed command reference and session close protocol
- Use `bd remember` for durable project facts — not per-tool memory files, which fragment across accounts; keep per-operator preferences in your harness's own memory

**Architecture in one line:** issues live in a local Dolt DB; sync uses `refs/dolt/data` on your git remote; `.beads/issues.jsonl` is a passive export. See https://github.com/gastownhall/beads/blob/main/docs/core-concepts/sync-concepts.md for details and anti-patterns.

## Agent Context Profiles

The managed Beads block is task-tracking guidance, not permission to override repository, user, or orchestrator instructions.

- **Conservative (default)**: Use `bd` for task tracking. Do not run git commits, git pushes, or Dolt remote sync unless explicitly asked. At handoff, report changed files, validation, and suggested next commands.
- **Minimal**: Keep tool instruction files as pointers to `bd prime`; use the same conservative git policy unless active instructions say otherwise.
- **Team-maintainer**: Only when the repository explicitly opts in, agents may close beads, run quality gates, commit, and push as part of session close. A current "do not commit" or "do not push" instruction still wins.

## Session Completion

This protocol applies when ending a Beads implementation workflow. It is subordinate to explicit user, repository, and orchestrator instructions.

1. **File issues for remaining work** - Create beads for anything that needs follow-up
2. **Run quality gates** (if code changed) - Tests, linters, builds
3. **Update issue status** - Close finished work, update in-progress items
4. **Handle git/sync by active profile**:
   ```bash
   # Conservative/minimal/default: report status and proposed commands; wait for approval.
   git status

   # Team-maintainer opt-in only, unless current instructions forbid it:
   git pull --rebase
   git push
   git status
   ```
5. **Hand off** - Summarize changes, validation, issue status, and any blocked sync/commit/push step

**Critical rules:**
- Explicit user or orchestrator instructions override this Beads block.
- Do not commit or push without clear authority from the active profile or the current user request.
- If a required sync or push is blocked, stop and report the exact command and error.
<!-- END BEADS INTEGRATION -->
"""

CLAUDE_MD_SECTIONS_AFTER = """\


## Build & Test

_Add your build and test commands here_

```bash
# Example:
# npm install
# npm test
```

## Architecture Overview

_Add a brief overview of your project architecture_

## Conventions & Patterns

_Add your project-specific conventions here_
"""

SETTINGS_JSON = """\
{
  "hooks": {
    "SessionStart": [
      {
        "hooks": [
          {
            "command": "bd prime --hook-json",
            "type": "command"
          }
        ],
        "matcher": ""
      }
    ]
  }
}
"""


def beads_section(text):
    """bd init's section of a CLAUDE.md, marker lines included; empty when there is none."""
    lines = (text or "").splitlines(keepends=True)
    starts = [i for i, line in enumerate(lines) if line.startswith(BEADS_BEGIN)]
    ends = [i for i, line in enumerate(lines) if line.startswith(BEADS_END)]
    return "".join(lines[starts[0] : ends[0] + 1]) if starts and ends else ""


def bd_init_claude_md():
    return CLAUDE_MD_INTRO + BEADS_SECTION + CLAUDE_MD_SECTIONS_AFTER


def bd_init_settings():
    return SETTINGS_JSON
