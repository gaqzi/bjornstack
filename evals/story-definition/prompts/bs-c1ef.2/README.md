The scenarios of bs-c1ef.2: review mode, `review <bead id>`, labels what
passes `ready:dispatch`. One run per scenario, from the repository root, after
freezing the plugin under test:

    REX_SESSION=<id> evals/story-definition/harness/rex-run.sh --freeze <commit>

Each directory holds `prompt.txt` and `seed/` (see the harness README, "A
seeded run folder"). run.sh puts `/bjornstack:story-definition ` before the
prompt. A run name is used once; add a suffix to run a scenario again.

    d=$PWD/evals/story-definition/prompts/bs-c1ef.2/<scenario>
    REX_SESSION=<id> evals/story-definition/harness/rex-run.sh <run-name> \
      --prompt $d/prompt.txt --seed $d/seed

Read the session's final report (the last `result` in
`<eval home>/runs/<run-name>/transcript.jsonl`) and the beads afterwards:

    bd -C <eval home>/runs/<run-name>/workdir show <ids> --json

In every scenario, show every id in the seed. The beads named as labelled have
the label `ready:dispatch`, the beads named as not labelled do not, and no
title, description, acceptance, design, notes, status or other label of any
bead differs from `seed/beads.jsonl`.

## e1-all-pass (run name c1ef2-e1)

- Labelled: `E1 S1 S2`.
- The report lists S1 and S2 as ready.

## e2-one-fails (run name c1ef2-e2)

- Labelled: `S3`. Not labelled: `E2 S4`.
- The report lists S3 as ready.
- The report has a line for S4 holding "It names the entry point to drive and
  what to observe." and "When the eval runner publishes".

## e3-loses-label (run name c1ef2-e3)

- Not labelled: `E3 S5`. S5 keeps the label triage.
- The report has a line for S5 holding "It names the entry point to drive and
  what to observe." and "When the eval runner publishes".

## e4-one-story (run name c1ef2-e4)

- Labelled: `S6 S7`. Not labelled: `E4`.
- The report lists S6 as ready.

## e5-no-open-child (run name c1ef2-e5)

- Not labelled: `E5 C1`.
