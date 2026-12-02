# bs-09g.3: which index wording loads what a choice needs

- Question: which index wording loads what a choice needs, screened on
  single choices, then compared on whole sessions against front-loading
  with its tenets named?
- Base: 10b3e0683db56e9f212cacb2cb0295e7ed877e1e on main, for every
  variation.
- Model: claude-opus-5-5. Three briefkasten sessions per variation.
- Verdict: w (v4), narrow-1 (v3) and narrow-2 (v6) all held against
  front-tenets; w cost and read least. The owner picked v4.
- Results: evals/story-definition/results.md on main, bs-09g.3 section
  (commit 970abf7).

## Variations

- `arms/front-tenets/`: everything up front, tenets named (the control).
- `arms/w/`: index v4 (the same content as bs-09g.2's w).
- `arms/narrow-1/`: index v3.
- `arms/narrow-2/`: index v6.

Each replaces plugin/skills/story-definition/ (it deletes files there,
so the whole directory is kept). See REBUILD.md at the branch root.

## Evidence

`evidence/screen/` (single-choice screen of v1 to v6) and
`evidence/score/` (blind scoring packets and their mapping).
