# The four whole-session arms on new testing text, runs 2026-12-21, claude-opus-5-6

The bs-09g.3 comparison re-run once (bs-jc8k.1), because the testing
strategy text the arms load changed in bs-x5gi (bs-3k3).

- Base: the commit "Give a web page its own black-box budget
  (bs-yqbr)", then the head of the branch
  worktree-bs-jc8k-browser-test-layers. It was on no pushed main commit,
  unlike the base bs-bic asks for. A rebase rewrites its sha, so it is
  named by its subject and by the trees the guidance is made from, as
  run: `strategies/` c670a68991e6e578a271ca0ca14f92ecade2c84e and
  `tenets/` d7adacd24227403b28bbb60246e9e1ec5d695aff.
- Inputs: the labels, key, spec and stand-in as this spike's README.
  The arms' own files and the scorer brief are
  `evals/story-definition/prompts/bs-jc8k.1/` on the same branch, first
  committed as "Fix the loading re-run's arms and labels
  (bs-jc8k.1)". They were not pushed before the first run, as bs-bic
  asks. That they came first rests on the commit time, 2026-12-21
  21:34:46 +0100, against the first run directory's, 21:34:59. The
  folder's README wording was corrected after the runs; the files the
  arms and scorers used are these blobs:
  - front-tenets/SKILL.md 994bf46bcb2c16d3ead735330d9870f6072770fd
  - narrow-1/index.md 26652888900616bc8106a88e2e2d2df252225e47
  - narrow-2/index.md 42a7a3a409aad7326de9808c50e08d2d51bfdcb5
  - score-brief.md e9156e9260e038d142317a59e4e98f6f89f5d8b9
- Arms as run (rebuilt commit, on no branch; tree id), built by
  `build.sh` with this spike's `variations/*/SKILL.md` and
  `../build/`, not by this spike's variation folders:
  - front-tenets: e8fe7e0, tree 3bf660ab97bd67b73c7a3f50134b7df37894ad43
  - w: afa817e, tree b192d1164aa1bda07a24f6405520ca9a957e013b
  - narrow-1: 006ed3c, tree 83361e1bb04eb0d19f5f7458ff3e430e74b817e9
  - narrow-2: a5cfc7e, tree 3596c55550746f568bf1da09e47e9f7e9f2465db
- `build.sh` names the worktree it ran in; change its `cd` line to
  rebuild. It finds the base by its subject and takes `strategies/` and
  `tenets/` from the trees above. An arm's tree also holds the base's
  other files, so a rewritten base that changed any of them gives
  another tree id. Run after the runs on the base as run, it gave the
  same four trees.
- Command: `arm.sh <arm> <commit> <ft|w|n1|n2>`, which runs
  `rex-run.sh --freeze <commit>`, then `rex-run.sh
  jc8k1-<ft|w|n1|n2>-<n> --prompt
  <abs>/evals/story-definition/prompts/bs-09g.2/briefkasten.txt
  --stand-in <abs>/evals/story-definition/prompts/bs-09g.2/standin.txt`,
  n = 1 to 3. All 12 ended on the stand-in's DONE; none was re-run.
- Model: claude-opus-5-6 (bs-09g.3 ran claude-opus-5-5, so the model
  changed along with the text). Claude Code 2.1.354.
- Harness: evals/story-definition/harness/ at the base (unchanged
  through the inputs commit).
- Scorers: four claude-sonnet-5-6 agents given the scorer brief. A and C
  scored S01 to S06, B and D scored S07 to S12.
- Cost: sessions $15.93, stand-in $0.75; scorers not counted.

## Verdict

Matches of 45: front+tenets 32, W 30, narrow-1 27, narrow-2 31. Bar 29.
W and narrow-2 hold; narrow-1 does not; front+tenets leads every indexed
arm. The owner ruled the choice recorded in bs-dum unchanged. Tables
and readings: evals/story-definition/results.md, section "bs-09g.3
re-run on the new testing text, 2026-12-21".

## Kept and left out

- Kept: `score/` (packets S01 to S12, the four scorers' outputs A to D,
  `mapping.json` from packet to run), `build.sh`, `arm.sh`,
  `packets.py`, `arms.txt`.
- Left out: the run directories (`~/workspace/bjornstack-evals/runs/
  jc8k1-*`), kept only on the machine that ran them.
