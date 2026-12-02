# Spikes envisioned 2026-12-01

## bs-09g.2-full-setting-run/

- Bead: bs-09g.2, "See whether loading only the strategies a choice
  needs holds up over a whole session" (epic bs-09g).
- Question: does W hold against loading everything up front over whole
  briefkasten sessions with a stand-in owner?
- Model: claude-opus-5-5. Three stand-in sessions per arm.
- Verdict: W did not hold, 27 against a bar of 33. The arms saw
  different tenets, so the comparison measured the setup.
- Fed: bs-b3m.
- Arms: `w` (index, then strategies whole), `front` (everything up
  front, no tenets).
- Results: evals/story-definition/results.md on main, bs-09g.2 section.
- Evidence: `evidence/score/`, the blind scoring packets S1 to S6 and
  `map.txt` (which session is which arm).

## bs-09g.3-index-wording/

- Bead: bs-09g.3, "Learn which index wording loads what a choice needs,
  with tenets in every arm" (epic bs-09g).
- Question: which index wording loads what a choice needs, screened on
  single choices, then the best compared on whole sessions against
  front-loading with its tenets named?
- Model: claude-opus-5-5. Three briefkasten sessions per arm.
- Verdict: `w` (v4), `narrow-1` (v3) and `narrow-2` (v6) all held
  against `front-tenets`; `w` cost and read least. The owner picked v4.
- Fed: bs-dum, bs-b3m, bs-3k3.
- Arms: `front-tenets` (the control), `w` (the same content as
  bs-09g.2's `w`), `narrow-1`, `narrow-2`.
- Results: evals/story-definition/results.md on main, bs-09g.3 section
  (commit 970abf7).
- Evidence: `evidence/screen/` (the single-choice screen, v1 to v6) and
  `evidence/score/` (blind scoring packets and their mapping).
