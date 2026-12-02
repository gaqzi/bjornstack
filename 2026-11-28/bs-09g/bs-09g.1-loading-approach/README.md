# bs-09g.1: which way of loading guidance makes the best design calls

- Bead: bs-09g.1, "Spike: find which way of loading guidance makes the
  best design calls" (epic bs-09g).
- Question: on single design choices, which way of loading the
  strategies makes the best calls: none, everything up front, the
  strategies picked loaded whole (W), steps only via an index (A), or
  yes/no triage to the same steps?
- Base: 10b3e0683db56e9f212cacb2cb0295e7ed877e1e on main. The runs use
  only its strategies/ and tenets/, through the build; the skill is not
  loaded. (strategies/ and tenets/ are the same from 0ec8a27 to 10b3e06,
  and the build on 10b3e06 gives the original `out/` exactly.)
- Inputs commit: none. The runs read no file from main: every input
  lived only in tmp/ and is kept here in `inputs/`, at its repo path:
  - `inputs/tmp/bs-09g-spike/`: the runner (`run.sh`, `compose.py`,
    `summarize.py`), the scorer (`score.py`), `extract.py` with its
    `format/`, the cases (`cases/`, `common/`), the shared prompt
    (`prompts/base.md`) and the owner's labels (`labels.json`).
  - `inputs/tmp/stories/bs-09g-cases.md`: the case set the owner
    labelled.
  - 4b019f3 on main (tagged bs-09g.1) changed the briefkasten key after
    the owner's answers to these cases; the runs do not read it.
- Harness: the spike's own runner, not evals/story-definition/harness/.
  It runs `claude -p` with Read only, on materials copied to a temp
  directory, with the model `claude-opus-5-5` (`SPIKE_MODEL`) and the
  Keychain token `bjornstack-evals`.
- Run command, from the rebuilt worktree's root (see REBUILD.md; no
  commit or freeze is needed, as tmp/ is gitignored):
  `tmp/bs-09g-spike/run.sh <approach> <case> <pass>` for each
  approach, case (`inputs/tmp/bs-09g-spike/cases/`) and pass 1 to 3,
  then `tmp/bs-09g-spike/score.py tmp/bs-09g-spike`.

## Variations

Each is one prompt, `tmp/bs-09g-spike/prompts/<name>.md`. Every
`.spike/build` runs `extract.py` on the base to make `tmp/bs-09g-spike/out/`
(whole strategies, steps, rationale, tenets, indexes), which run.sh
needs.

- `variations/floor/`: no guidance.
- `variations/front/`: every strategy up front.
- `variations/W/`: an index, then each strategy it picks read whole.
- `variations/A/`: only the steps it picks, through an index; rationale
  on request.
- `variations/triage/`: yes/no questions per area, leading to the same
  steps as A.

## Run sets

- `runs/2026-11-30-claude-opus-5-5/`: three passes, 5 approaches, 23
  cases, 345 runs. W recommended; the owner agreed. See its runs.md.
