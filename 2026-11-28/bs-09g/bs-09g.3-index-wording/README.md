# bs-09g.3: which index wording loads what a choice needs

- Bead: bs-09g.3, "Learn which index wording loads what a choice needs,
  with tenets in every arm" (epic bs-09g).
- Question: which index wording loads what a choice needs, screened on
  single choices, then the best compared on whole sessions against
  front-loading with its tenets named?
- Base: 10b3e0683db56e9f212cacb2cb0295e7ed877e1e on main, for every
  variation.
- Inputs commit: 11a31de2b122407acb0117588e82876403338142 on main.
  Paths:
  - `evals/story-definition/prompts/bs-09g.3/` (the six index wordings
    `index/v1.md` to `v6.md`, `choices.json`, `labels.md`,
    `cases-x1-x3.md`);
  - `evals/story-definition/prompts/bs-09g.2/` (the spec prompt and
    the stand-in the sessions used);
  - `evals/story-definition/keys/briefkasten.md` (the same text as at
    715452a, the key the runs were scored on);
  - `evals/story-definition/screen/` (stage 1's `screen.py`).
- Harness: stage 1, `evals/story-definition/screen/screen.py run
  <variants dir> <choices.json> <out dir> 3`, then `screen.py score`.
  Stage 2, evals/story-definition/harness/ at the base (unchanged
  through 11a31de): `rex-run.sh --freeze <rebuilt commit>`, then
  `rex-run.sh bs093-<ft|w|n1|n2>-<n> --prompt <abs path>/evals/story-definition/prompts/bs-09g.2/briefkasten.txt
  --stand-in <abs path>/evals/story-definition/prompts/bs-09g.2/standin.txt`,
  n = 1 to 3.

## Variations

Each holds only the files it writes, its `.spike/deletes` (8 files of
plugin/skills/story-definition/ it removes) and its `.spike/build`
(`../build/guidance.py`, the guidance copies). See REBUILD.md.

- `variations/front-tenets/`: SKILL.md: everything up front, tenets
  named (the control). Rebuilds the tree of a4e381d.
- `variations/w/`: SKILL.md and guidance/index.md: index v4, the same
  files as bs-09g.2's w. Rebuilds the tree of 3496c09.
- `variations/narrow-1/`: SKILL.md and guidance/index.md: index v3.
  Rebuilds the tree of f29427b.
- `variations/narrow-2/`: SKILL.md and guidance/index.md: index v6.
  Rebuilds the tree of 8224e60.
- `variations/shipped-index/`: no files of its own; `.spike/base`
  names e192137, the shipped skill with the w index, on
  integration/story-definition.
- `variations/shipped-index-fixed/`: no files of its own;
  `.spike/base` names 272170a, shipped-index after the tenet and id
  fixes, on integration/story-definition.
- `variations/shipped-batched/`: no files of its own; `.spike/base`
  names c9bfad8, shipped-index-fixed with the questions batched
  (bs-4w6), on integration/story-definition.
- `variations/shipped-batched-vendor/`: no files of its own;
  `.spike/base` names 4bafa40, shipped-batched plus the vendor-name
  ask (bs-4w6), on integration/story-definition.

## Run sets

- `runs/2026-12-01-claude-opus-5-5/`: the single-choice screen of v1 to
  v6, then three briefkasten sessions per variation. w, narrow-1 and
  narrow-2 all held against front-tenets; w cost and read least. The
  owner picked w (v4). See its runs.md.
- `runs/2026-12-02-claude-opus-5-5/`: the shipped skill against w and
  front-tenets, three briefkasten sessions each. Shipped matched most
  but never finished within the 20-answer limit. See its runs.md.
- `runs/2026-12-02-claude-opus-5-5-tenet-fixes/`: shipped-index-fixed,
  three briefkasten sessions. 38 of 45, as before the fixes; one run
  finished within the 20-answer limit. See its runs.md.
- `runs/2026-12-02-claude-opus-5-5-batched/`: shipped-batched, three
  briefkasten sessions. 44 of 45; every run finished within 7 turns.
  See its runs.md.
- `runs/2026-12-02-claude-opus-5-5-batched-vendor/`:
  shipped-batched-vendor, three briefkasten sessions. 44 of 45; x1.1
  matches in all three. See its runs.md.
- `runs/2026-12-21-claude-opus-5-6/`: the four whole-session arms on the
  testing text of bs-x5gi (bs-jc8k.1), three briefkasten sessions each.
  front-tenets 32 of 45, W 30, narrow-1 27, narrow-2 31; narrow-1 no
  longer holds. See its runs.md.
