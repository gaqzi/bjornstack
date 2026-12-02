# Shipped skill after batching, runs 2026-12-02, claude-opus-5-5

- Command: `tmp/int/arms.sh cp3a sd=c9bfad8` on
  integration/story-definition: `rex-run.sh --freeze c9bfad8`, then
  three `rex-run.sh cp3a-sd-<n>` runs with the bs-09g.2 spec and
  stand-in. All three exited 0.
- Model: claude-opus-5-5.
- Variation: shipped-batched, base c9bfad8 (unpushed): the
  architecture questions in one message, test times as a call, a
  builder's choice called as the session's pick (bs-4w6).
- Scores: results.md on integration/story-definition, section
  "Shipped skill after batching, 2026-12-02". 44 of 45 from both
  scorers; 5, 7 and 6 turns; every run wrote its design file.
- Kept here: `score/` (packets U01 to U03, the brief, `mapping.json`).
- Left out: the scorers' outputs (not kept by the driver; their
  per-label results are in results.md) and the run directories
  (`~/workspace/bjornstack-evals/runs/cp3a-sd-*`).
