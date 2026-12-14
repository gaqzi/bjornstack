# bs-sskf.1: which take-or-ask ask shape a cold reader follows best

- Bead: bs-sskf.1, "Get a decision point worked through before I am
  asked" (epic bs-sskf).
- Question: given the take-or-ask draft, its slots and a case, does a
  small cold reader write the message the scoring key expects, under
  the inline ask shape or the front-and-appendix one; which is shorter;
  can the owner answer from its front; and does a decision subagent
  running the draft match in every run?
- Base and inputs commit: 0b5ea7615d86b70c0ec8170fbee55b4f0ec3a304,
  the take-or-ask story commit "Work a decision point through before
  asking (bs-sskf.1)" on the feature branch
  worktree-bs-sskf-take-or-ask, which reaches main when the feature
  lands. The commit that first added this spike named 11a9d94, the same
  story commit before DESIGN.md and cases.md section 7 were pointed at
  this branch; the drafts and cases.md sections 1 to 6 are the same in
  both. Known: it was not pushed when these run sets were
  added (origin/main was 9ee6958), unlike bs-bic's rule for a base.
  Paths:
  - `plugin/skills/take-or-ask/evals/cases.md` (labels, slots block,
    preambles, case prompts, scoring key, the owner's (c) answers);
  - `plugin/skills/take-or-ask/evals/draft-inline.md` and
    `draft-front-and-appendix.md` (the variations, below);
  - `plugin/skills/take-or-ask/DESIGN.md` (scores, misses by cause,
    verdict).
- Harness: none beyond the command. Each run reads one self-contained
  `<cell>.prompt.txt`, assembled as cases.md section 3 says. Sets 8 to
  14 ran, from an empty directory outside the repository:
  `claude -p --model haiku --tools "" --strict-mcp-config --disable-slash-commands --setting-sources "" --no-session-persistence --output-format json < <cell>.prompt.txt`.
  Sets 1 to 7 ran each prompt as a subagent of the implementer's
  session. Each run set's runs.md says which.

## Variations

None is copied here: each exists on main once the feature lands, at the
inputs commit. Sets 1 to 13 ran earlier text of the same files; each
run's prompt file holds the exact text it read.

- `inline`: `plugin/skills/take-or-ask/evals/draft-inline.md`, the ask
  as lead, constraint list, each option with its check line and pros
  and cons, `Ruled out:` lines, example. Cells R1, R3, R5, R7, R9-inline.
- `front and appendix`: `plugin/skills/take-or-ask/evals/draft-front-and-appendix.md`,
  the lead, constraint list and one line per option in front, the rest
  under `Working`. Cells R2, R4, R6, R8, R9-fa. It ships: SKILL.md is
  this draft without its decision-subagent section.
- `decision subagent`: either draft's section "Running it as a decision
  subagent", read with cases.md's subagent preamble. Cells D2-inline,
  D2-fa, D4-inline, D4-fa. Not offered (11 of 12 in set 14).

## Run sets

All ran on 2026-12-14 on claude-haiku-5-5; 351 runs in all (the two
probe runs of the harness are in no set and not kept).

- `runs/2026-12-14-claude-haiku-5-5-set-01/` to `-set-07/`: each cell
  once (12 to 14 runs per set), one set per fix round of the story.
- `runs/2026-12-14-claude-haiku-5-5-set-08/` to `-set-12/`: all 14
  cells, three runs each (42 per set), decided on summed matches.
- `runs/2026-12-14-claude-haiku-5-5-set-13/`: the C3 cells only, three
  runs each, after the owner-approved line in the C3 case prompt.
- `runs/2026-12-14-claude-haiku-5-5-set-14/`: all 14 cells, three runs
  each, on the shipped text; the final table. Inline and front and
  appendix 12 of 12 each on (a), front and appendix shorter (207 words
  against 299), so it ships.

Each run set's runs.md gives its command, model, version and files.
