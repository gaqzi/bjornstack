# Shipped skill after batching and the vendor-name ask, runs 2026-12-02, claude-opus-5-5

- Command: `bash tmp/int/arms.sh cp3c sd=4bafa40` on
  integration/story-definition, as for the batched run set. All three
  exited 0. An earlier attempt, cp3b, died during its first run and
  is not scored.
- Model: claude-opus-5-5.
- Variation: shipped-batched-vendor, base 4bafa40 (unpushed):
  shipped-batched plus asking the name of a part named after a vendor
  (bs-4w6).
- Scores: results.md on integration/story-definition, section
  "Shipped skill after batching, 2026-12-02". 44 of 45 from both
  scorers; x1.1 matches in 3 of 3; one run misses x1.6.
- Kept here: `score/` (packets V01 to V03, the brief, scorers A and B
  as condensed by the driver, `mapping.json`).
- Left out: the run directories
  (`~/workspace/bjornstack-evals/runs/cp3c-sd-*`).
