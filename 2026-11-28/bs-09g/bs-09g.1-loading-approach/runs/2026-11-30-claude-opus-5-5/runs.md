# bs-09g.1 runs, 2026-11-30, claude-opus-5-5

- Command lines: `run.sh <approach> <case> <pass>` for the 5
  approaches, 23 cases and passes 1 to 3 (345 runs, none failed), then
  `score.py`, then the hand scoring (`hand1.py`, `hand/combine.py`).
  The exact invocations were not recorded.
- Model: claude-opus-5-5 (`run.sh` passes `--model`; every log line
  says so). Approved by the owner on bs-09g.1, 2026-11-30 (T18).
- `claude --version`: not recorded.
- Harness commit: the runner in this spike's `inputs/`; no harness from
  main.
- Inputs commit: none; the inputs are in this spike's `inputs/`.
- Guidance: `out/`, made by `extract.py` from main's strategies/ and
  tenets/. The build on base 10b3e06 gives it byte for byte (checked
  2026-12-02). Rebuilt tree id: none, as the runs read no committed
  tree; `out/` lives in gitignored tmp/.
- Verdict: W recommended; the owner agreed. W matched 74 of 123 against
  front's 73, reading about 28 KB per run against 124 KB. Steps only
  (A) matched 61. Full result: `beads/result.md`.
- Kept here: `scores.tsv`, `hand-queue.md`, the hand scoring (`hand/`,
  `hand1.py`), the per-run logs (`logs/`), the beads drafted from the
  results (`beads/`), the owner's comments (`clash-comment.md`,
  `k2-comment.md`) and 8 runs set aside, with their transcripts
  (`runs-aside/`).
- Left out: the full run transcripts (`runs/`, 34 MB), which stayed in
  tmp/bs-09g-spike/runs/ on the machine that ran them.
