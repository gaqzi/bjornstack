# bs-09g: load only the guidance a decision needs

The epic bs-09g asks whether story-definition can load less of its
strategies and tenets, only when a choice needs them, and still make
the same design calls at lower cost. Its beads hold the why, the
owner's words and the results; read them with `bd show <id>`.

| Bead | Spike | Question |
|---|---|---|
| bs-09g.1 | `bs-09g.1-loading-approach/` | On single choices, which way of loading the strategies makes the best calls? |
| bs-09g.2 | `bs-09g.2-full-setting-run/` | Does loading only the strategies a choice needs hold over a whole session? |
| bs-09g.3 | `bs-09g.3-index-wording/` | Which index wording loads what a choice needs, with the tenets in every variation? |

`build/guidance.py` makes the guidance copies (whole strategies, their
rationale, two tenets) that every bs-09g.2 and bs-09g.3 variation reads.
Each variation's `.spike/build` runs it; the copies are never stored.
On base 10b3e06 it gives the same files as bs-09g.1's `extract.py`.

Results: evals/story-definition/results.md on main, one section per
spike. Decisions fed: bs-dum, bs-b3m, bs-3k3.
