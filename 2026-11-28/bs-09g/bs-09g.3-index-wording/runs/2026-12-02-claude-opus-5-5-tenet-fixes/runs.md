# Shipped skill after the tenet fixes, runs 2026-12-02, claude-opus-5-5

- Command: `tmp/int/arms.sh cp2 sd=272170a` on
  integration/story-definition: `rex-run.sh --freeze 272170a`, then
  three `rex-run.sh cp2-sd-<n>` runs with the bs-09g.2 spec and
  stand-in, as in the 2026-12-02 run set. All three exited 0.
- Model: claude-opus-5-5.
- Variation: shipped-index-fixed, base 272170a (unpushed), e192137
  plus the bs-2c3, bs-279/bs-7xs and bs-6mq commits.
- Scores: results.md on integration/story-definition, section
  "Shipped skill after the tenet fixes, 2026-12-02" (commit f6cf2dc).
  38 of 45, as before the fixes; one run of three finished within
  run.sh's 20 answers.
- Kept here: `score/` (packets T01 to T03, the brief with three added
  readings given in the scorers' prompts, scorers E and F,
  `mapping.json`).
- Left out: the run directories (`~/workspace/bjornstack-evals/runs/
  cp2-sd-*`).
