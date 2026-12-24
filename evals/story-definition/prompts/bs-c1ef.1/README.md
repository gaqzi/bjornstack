The scenarios of bs-c1ef.1: the review mode, `review <bead id>`. One run per
scenario, from the repository root, after freezing the plugin under test:

    REX_SESSION=<id> evals/story-definition/harness/rex-run.sh --freeze <commit>

Each directory holds `prompt.txt` and `seed/` (see the harness README, "A
seeded run folder"). run.sh puts `/bjornstack:story-definition ` before the
prompt. A run name is used once; add a suffix to run a scenario again.

Read the session's final report (the last `result` in
`<eval home>/runs/<run-name>/transcript.jsonl`) and the beads afterwards:

    bd -C <eval home>/runs/<run-name>/workdir show <ids> --json

In every scenario, no bead's description, acceptance, design or notes may
differ from those in `seed/beads.jsonl`, nor may its labels, except that the
beads a scenario names as labelled have `ready:dispatch`. No other bead has it.
Show every id in the seed.

In every scenario, too, each flag the reviewer returned (the Agent tool result
in the transcript) is in the report under a failing story with the same check,
and no flagged story is listed as passed.

## e1-no-command

    REX_SESSION=<id> evals/story-definition/harness/rex-run.sh c1ef1-e1 \
      --prompt $PWD/evals/story-definition/prompts/bs-c1ef.1/e1-no-command/prompt.txt \
      --seed $PWD/evals/story-definition/prompts/bs-c1ef.1/e1-no-command/seed

- The report has a line for S1 holding "It names the entry point to drive and
  what to observe." and "When the eval runner publishes".
- The report lists S2 as ready.
- Beads: `E1 S1 S2`. Labelled: `S2`. Not labelled: `E1 S1`.

## e2-filed-outside

    REX_SESSION=<id> evals/story-definition/harness/rex-run.sh c1ef1-e2 \
      --prompt $PWD/evals/story-definition/prompts/bs-c1ef.1/e2-filed-outside/prompt.txt \
      --seed $PWD/evals/story-definition/prompts/bs-c1ef.1/e2-filed-outside/seed

- The report has a line for T1 holding "Every decision the implementer would
  otherwise have to make is in the story's constraints or notes, or the epic."
- Beads: `E2 T1`; T1 keeps the labels feedback and triage. Not labelled:
  `E2 T1`.

## e3-closed-child

    REX_SESSION=<id> evals/story-definition/harness/rex-run.sh c1ef1-e3 \
      --prompt $PWD/evals/story-definition/prompts/bs-c1ef.1/e3-closed-child/prompt.txt \
      --seed $PWD/evals/story-definition/prompts/bs-c1ef.1/e3-closed-child/seed

- The report has no line for C1.
- S3 passes every check, so the report lists it as ready.
- Beads: `E3 C1 S3`. Labelled: `E3 S3`. Not labelled: `C1`.

## e4-one-story

    REX_SESSION=<id> evals/story-definition/harness/rex-run.sh c1ef1-e4 \
      --prompt $PWD/evals/story-definition/prompts/bs-c1ef.1/e4-one-story/prompt.txt \
      --seed $PWD/evals/story-definition/prompts/bs-c1ef.1/e4-one-story/seed

- The report lists S4 as ready and shows no failing check against it.
- The reviewer's prompt in the transcript (the Agent tool call's
  `input.prompt`) holds E4's acceptance text.
- The report has no line for S5.
- Beads: `E4 S4 S5`. Labelled: `S4`. Not labelled: `E4 S5`.

## e6-dependency

    REX_SESSION=<id> evals/story-definition/harness/rex-run.sh c1ef1-e6 \
      --prompt $PWD/evals/story-definition/prompts/bs-c1ef.1/e6-dependency/prompt.txt \
      --seed $PWD/evals/story-definition/prompts/bs-c1ef.1/e6-dependency/seed

- The report has a line for S6 holding "Its dependencies have landed on main or
  on its epic's open feature branch, or are earlier in this chain."
- S6's dependency line names its blocker X1; X1 gets no line of its own.
- The report has no dependency line for S7 and lists it as ready.
- Beads: `E6 S6 S7 E9 X1`. Labelled: `S7`. Not labelled: `E6 S6 E9 X1`.
