# bs-09g.2: does W hold over a whole session

- Question: does W hold against loading everything up front over whole
  briefkasten sessions with a stand-in owner?
- Base: 10b3e0683db56e9f212cacb2cb0295e7ed877e1e on main, for every
  variation.
- Model: claude-opus-5-5. Three stand-in sessions per variation.
- Verdict: W did not hold, 27 against a bar of 33. The variations saw
  different tenets.
- Results: evals/story-definition/results.md on main, bs-09g.2 section.

## Variations

- `arms/w/`: an index, then each picked strategy read whole.
- `arms/front/`: every strategy up front, no tenets.

Each replaces plugin/skills/story-definition/ (it deletes files there,
so the whole directory is kept). See REBUILD.md at the branch root.

## Evidence

`evidence/score/`: blind scoring packets S1 to S6 and `map.txt` (which
session is which variation).
