# bs-09g.2: does W hold over a whole session

- Bead: bs-09g.2, "See whether loading only the strategies a choice
  needs holds up over a whole session" (epic bs-09g).
- Question: does W hold against loading everything up front over whole
  briefkasten sessions with a stand-in owner?
- Base: 10b3e0683db56e9f212cacb2cb0295e7ed877e1e on main, for every
  variation.
- Inputs commit: a1fdd1cf582e2f22267d2bbc8952eae4d7a9b46c on main.
  Paths:
  - `evals/story-definition/prompts/bs-09g.2/` (the spec prompt
    `briefkasten.txt`, the stand-in `standin.txt`);
  - `evals/story-definition/keys/briefkasten.md` (the key as fixed
    before the runs, 4b019f3's text).
- Harness: evals/story-definition/harness/ at the base (unchanged
  through 11a31de). Freeze the rebuilt commit, then run each session:
  `evals/story-definition/harness/rex-run.sh --freeze <rebuilt commit>`
  and `evals/story-definition/harness/rex-run.sh bs092-<variation>-<n>
  --prompt <abs path>/evals/story-definition/prompts/bs-09g.2/briefkasten.txt
  --stand-in <abs path>/evals/story-definition/prompts/bs-09g.2/standin.txt`,
  n = 1 to 3. Pass absolute paths: a relative one resolves against the
  eval home.

## Variations

Each holds only the files it writes, its `.spike/deletes` (8 files of
plugin/skills/story-definition/ it removes) and its `.spike/build`
(`../build/guidance.py`, the guidance copies). See REBUILD.md.

- `variations/w/`: SKILL.md and guidance/index.md: an index, then each
  picked strategy read whole. Rebuilds the tree of 3496c09.
- `variations/front/`: SKILL.md: every strategy up front, no tenets.
  Rebuilds the tree of 9a8c481.

## Run sets

- `runs/2026-11-30-claude-opus-5-5/`: three stand-in sessions per
  variation. W did not hold, 27 against a bar of 33; the variations saw
  different tenets. See its runs.md.
