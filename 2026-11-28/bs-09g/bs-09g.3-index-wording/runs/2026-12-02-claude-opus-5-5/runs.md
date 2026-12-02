# Shipped skill with the index, runs 2026-12-02, claude-opus-5-5

- Command: `tmp/int/arms.sh cp1b sd=e192137 w=95b6366 ft=e529464` on
  integration/story-definition, which for each arm runs
  `rex-run.sh --freeze <commit>`, then `rex-run.sh cp1b-<arm>-<n>
  --prompt <abs>/evals/story-definition/prompts/bs-09g.2/briefkasten.txt
  --stand-in <abs>/evals/story-definition/prompts/bs-09g.2/standin.txt`,
  n = 1 to 3. All nine exited 0; none was re-run. An earlier attempt,
  cp1-sd-1 to 3, died when the network dropped and is not scored.
- Model: claude-opus-5-5.
- Harness: evals/story-definition/harness/ at e192137 (unchanged from
  6c32768).
- Inputs: as this spike's README; the labels and key are unchanged.
- Variations as run:
  - shipped-index: e192137 on integration/story-definition, itself the
    tree (`.spike/base`); not on a pushed main commit.
  - w: rebuilt on 6c32768 as 95b6366.
  - front-tenets: rebuilt on 6c32768 as e529464.
- Scores and verdict: evals/story-definition/results.md on
  integration/story-definition, section "Shipped skill with the index,
  2026-12-02" (commit 5ae7f99). Shipped 38 of 45, W 32, front+tenets
  29; no shipped session wrote a complete design file within run.sh's
  20 answers, at about $24 a session against about $3.
- Kept here: `score/` (packets S01 to S09, the brief, the four
  scorers' outputs A to D, `mapping.json`).
- Left out: the run directories (`~/workspace/bjornstack-evals/runs/
  cp1b-*`), kept only on the machine that ran them.
