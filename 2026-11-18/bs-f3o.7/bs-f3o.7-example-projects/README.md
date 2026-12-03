# bs-f3o.7: the example projects after the cp-5 fixes

- Bead: bs-f3o.7, "Story definition that designs the way the owner
  builds".
- Question: after fixing what the cp-4 failures showed was the
  skill's fault, does the shipped skill pass the tuning projects P3
  to P6, three sessions each, and the held-out P2?
- Base: each variation's `.spike/base`, a commit on
  integration/story-definition. Not pushed, and not on main: a
  deviation from bs-bic, flagged in docs/checkpoints/cp-5.md.
- Inputs commit: a8efe66 on integration/story-definition (not
  pushed). Paths: `evals/story-definition/specs/`,
  `evals/story-definition/prompts/p<n>-*/` (prompt, stand-in, labels),
  `evals/story-definition/keys/p<n>-*.md`. The keys changed between
  rounds only for unfair items, each with a "Changed at cp-5" note;
  each round was scored on the keys at its base.
- Harness: evals/story-definition/harness/ at each base:
  `rex-run.sh --freeze <base>`, then `rex-run.sh <round>-<project>-<n>
  --prompt <abs path>/evals/story-definition/prompts/<project>/prompt.txt
  --stand-in <abs path>/evals/story-definition/prompts/<project>/standin.txt`,
  n = 1 to 3.

## Variations

Each has no files of its own; `.spike/base` names its commit.

- `variations/cp5a/`: 96e2b2a, the owner present unless told away,
  strategy reads in Verification and the architecture table.
- `variations/cp5b/`: e6da1cb, that text narrowed after review.
- `variations/cp5c/`: 25a5e86, the pair budget, parts before second
  features.
- `variations/cp5d/`: 077de23, failure identities in the architecture
  table.
- `variations/cp5e/`: a8efe66, a shipped fake counts as an
  implementation; parts ordered first.

## Run sets

- `runs/2026-12-03-claude-opus-5-5-cp5a/` to `-cp5e/`: three sessions
  per tuning project per round; cp5e also holds the one P2 session.
  Each project folder keeps the blind packets, the brief,
  `mapping.json` and scorers A and B as condensed by the driver. The
  run directories (`~/workspace/bjornstack-evals/runs/cp5*`) are left
  out. Passing runs, A / B, on cp5e: P3 3 / 3, P4 1 / 1, P5 1 / 2,
  P6 2 / 2.
